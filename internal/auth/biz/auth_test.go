package biz

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	ke "github.com/go-kratos/kratos/v3/errors"
	"golang.org/x/crypto/bcrypt"
)

type testUsers struct {
	user             *User
	err              error
	setPasswordCalls int
}

func (u *testUsers) Create(context.Context, User) (*User, error) { return u.user, u.err }
func (u *testUsers) ByEmail(context.Context, string) (*User, error) {
	if u.user == nil && u.err == nil {
		return nil, ErrNotFound
	}
	return u.user, u.err
}
func (u *testUsers) ByID(context.Context, string) (*User, error)               { return u.user, u.err }
func (u *testUsers) Update(context.Context, string, UserUpdate) (*User, error) { return u.user, u.err }
func (u *testUsers) SetPassword(context.Context, string, string) error {
	u.setPasswordCalls++
	return u.err
}

// testSessions models the Redis store: two atomically reserved login budgets and
// a rotating session secret with replay revocation.
type testSessions struct {
	mu       sync.Mutex
	failures map[string]int
	code     bool
	allow    bool

	uid       string
	version   int64
	current   map[string]string
	revokeAll []string
	// used maps "<sid>:<consumed secret>" to the secret it was rotated to.
	used    map[string]string
	revoked map[string]bool
}

func newTestSessions() *testSessions {
	return &testSessions{
		failures: map[string]int{},
		allow:    true,
		current:  map[string]string{},
		used:     map[string]string{},
		revoked:  map[string]bool{},
	}
}

func (s *testSessions) Create(_ context.Context, sid, id, secret string, version int64, _ time.Duration) error {
	s.current[sid], s.uid, s.version = secret, id, version
	return nil
}
func (s *testSessions) Lookup(_ context.Context, sid string) (string, int64, error) {
	if _, ok := s.current[sid]; !ok {
		return "", 0, ErrInvalidSession
	}
	return s.uid, s.version, nil
}
func (s *testSessions) Rotate(_ context.Context, sid, old, next string, _ time.Duration) (string, int64, error) {
	current, ok := s.current[sid]
	if !ok || s.revoked[sid] || old == next {
		return "", 0, ErrInvalidSession
	}
	marker := sid + ":" + old
	if current != next {
		if current != old {
			// Replaying a consumed secret revokes the whole session.
			if _, consumed := s.used[marker]; consumed {
				delete(s.current, sid)
				s.revoked[sid] = true
			}
			return "", 0, ErrInvalidSession
		}
		s.used[marker] = next
		s.current[sid] = next
		return s.uid, s.version, nil
	}
	// Already rotated to next: only the exact pair counts as a retry.
	if s.used[marker] == next {
		return s.uid, s.version, nil
	}
	return "", 0, ErrInvalidSession
}
func (s *testSessions) RevokeSession(_ context.Context, sid, secret string) error {
	// Only a secret this session issued (current or rotated away) counts.
	_, consumed := s.used[sid+":"+secret]
	known := s.current[sid] == secret || consumed
	if !known {
		return nil
	}
	delete(s.current, sid)
	s.revoked[sid] = true
	return nil
}
func (s *testSessions) RevokeAll(_ context.Context, id string) error {
	s.revokeAll = append(s.revokeAll, id)
	return nil
}
func (s *testSessions) PutCode(context.Context, string, string, time.Duration) (CodeRollback, error) {
	return func(context.Context) error { return nil }, nil
}
func (s *testSessions) ConsumeCode(context.Context, string, string) (CodeRollback, error) {
	if !s.code {
		return nil, nil
	}
	return func(context.Context) error { return nil }, nil
}
func (s *testSessions) Allow(context.Context, string, int, time.Duration) (bool, error) {
	return s.allow, nil
}
func (s *testSessions) RefundAllow(context.Context, string) error { return nil }
func (s *testSessions) ClearLoginFailures(_ context.Context, source, account string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.failures, "account:"+source+"|"+account)
	return nil
}
func loginKeys(source, account string) (string, string) {
	return "source:" + source, "account:" + source + "|" + account
}
func (s *testSessions) ReserveLogin(_ context.Context, source, account string, sourceMax, accountMax int, _ time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	peer, target := loginKeys(source, account)
	s.failures[peer]++
	s.failures[target]++
	// Admission is compared after spending, exactly like the Redis script.
	return s.failures[peer] <= sourceMax && s.failures[target] <= accountMax, nil
}
func (s *testSessions) RefundLogin(_ context.Context, source, account string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	peer, target := loginKeys(source, account)
	if s.failures[peer]--; s.failures[peer] <= 0 {
		delete(s.failures, peer)
	}
	delete(s.failures, target)
	return nil
}
func (s *testSessions) budget(key string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.failures[key]
}

type testTokens struct{}

func (testTokens) Sign(string, time.Duration) (string, time.Time, error) {
	return "access", time.Now(), nil
}
func (testTokens) Verify(string) (string, error) { return "user", nil }

func password(t *testing.T, plain string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return string(hash)
}

func TestInvalidResetCodeDoesNotHash(t *testing.T) {
	sessions := newTestSessions()
	uc := New(&testUsers{}, sessions, nil, testTokens{})
	hashes := 0
	uc.hashPassword = func(string) (string, error) { hashes++; return "", nil }
	if err := uc.ResetPassword(context.Background(), "test@example.com", "wrong", "valid-password"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("reset: %v", err)
	}
	if hashes != 0 {
		t.Fatal("hashed password for invalid code")
	}
	sessions.allow = false
	if err := uc.ResetPassword(context.Background(), "test@example.com", "wrong", "valid-password"); !errors.Is(err, ErrLimited) {
		t.Fatalf("limited reset: %v", err)
	}
	if hashes != 0 {
		t.Fatal("hashed password for limited request")
	}
}

// codeSessions records the verification material without coupling the usecase
// test to a particular storage driver.
type codeSessions struct {
	*testSessions
	codes  map[string]string
	expiry time.Duration
}

func (s *codeSessions) PutCode(_ context.Context, key, code string, ttl time.Duration) (CodeRollback, error) {
	old := s.codes[key]
	s.codes[key] = code
	s.expiry = ttl
	return func(context.Context) error {
		if s.codes[key] == code {
			s.codes[key] = old
		}
		return nil
	}, nil
}
func (s *codeSessions) ConsumeCode(_ context.Context, key, code string) (CodeRollback, error) {
	if s.codes[key] != code {
		return nil, nil
	}
	delete(s.codes, key)
	return func(context.Context) error {
		if s.codes[key] == "" {
			s.codes[key] = code
		}
		return nil
	}, nil
}

type capturedMail struct {
	email, purpose, code string
	calls                int
	err                  error
}

func (m *capturedMail) Enqueue(_ context.Context, email, purpose, code string) error {
	m.email, m.purpose, m.code = email, purpose, code
	m.calls++
	return m.err
}

func TestSendCodeQueuesCodeAndRegistrationConsumesIt(t *testing.T) {
	sessions := &codeSessions{testSessions: newTestSessions(), codes: map[string]string{}}
	mailer := &capturedMail{}
	users := &testUsers{}
	uc := New(users, sessions, mailer, testTokens{})
	// Keep the leading zero explicit: OTPs must remain strings end to end.
	uc.verificationCode = func() (string, error) { return "004219", nil }
	if err := uc.SendCode(context.Background(), " User@Example.com ", "register"); err != nil {
		t.Fatal(err)
	}
	if mailer.calls != 1 || mailer.email != "user@example.com" || mailer.purpose != "register" || mailer.code != "004219" {
		t.Fatalf("unexpected mail: %+v", mailer)
	}
	if sessions.codes["register:user@example.com"] != mailer.code || sessions.expiry != 10*time.Minute {
		t.Fatalf("code not stored with expected key and expiry: %+v", sessions)
	}
	if _, err := uc.Register(context.Background(), "user@example.com", "password", "bad-code", "Test"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("wrong code: %v", err)
	}
	users.user = &User{ID: "created", Email: "user@example.com"}
	if _, err := uc.Register(context.Background(), "user@example.com", "password", mailer.code, "Test"); err != nil {
		t.Fatalf("registration with delivered code: %v", err)
	}
	if _, err := uc.Register(context.Background(), "user@example.com", "password", mailer.code, "Test"); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("reused code: %v", err)
	}
}

func TestSendRegistrationCodeStopsBeforeSending(t *testing.T) {
	lookupFailure := errors.New("directory unavailable")
	tests := []struct {
		name        string
		users       *testUsers
		want        error
		sourceCount int
	}{
		{"existing email", &testUsers{user: &User{ID: "existing", Email: "user@example.com"}}, ErrEmailExists, 1},
		{"lookup failure", &testUsers{err: lookupFailure}, lookupFailure, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sessions := newQuotaSessions()
			mailer := &capturedMail{}
			uc := New(tt.users, sessions, mailer, testTokens{})
			generated := false
			uc.verificationCode = func() (string, error) { generated = true; return "123456", nil }
			ctx := WithLoginSource(context.Background(), "10.0.0.1")
			if err := uc.SendCode(ctx, " User@Example.com ", "register"); !errors.Is(err, tt.want) {
				t.Errorf("SendCode = %v, want %v", err, tt.want)
			}
			if generated || mailer.calls != 0 {
				t.Errorf("verification code generated = %v, queued mail = %d", generated, mailer.calls)
			}
			if got := sessions.count("send:user@example.com"); got != 0 {
				t.Errorf("address quota used = %d, want 0", got)
			}
			if got := sessions.count("send-source:10.0.0.1"); got != tt.sourceCount {
				t.Errorf("source quota used = %d, want %d", got, tt.sourceCount)
			}
		})
	}
}

func TestSendCodeStopsWhenGenerationFails(t *testing.T) {
	sessions := &codeSessions{testSessions: newTestSessions(), codes: map[string]string{}}
	mailer := &capturedMail{}
	uc := New(&testUsers{}, sessions, mailer, testTokens{})
	failure := errors.New("random source unavailable")
	uc.verificationCode = func() (string, error) { return "", failure }
	if err := uc.SendCode(context.Background(), "user@example.com", "register"); !errors.Is(err, failure) {
		t.Fatalf("got %v", err)
	}
	if len(sessions.codes) != 0 || mailer.calls != 0 {
		t.Fatal("verification material was created after generation failed")
	}
}

func TestVerificationCodeFormat(t *testing.T) {
	for i := 0; i < 20; i++ {
		code, err := newVerificationCode()
		if err != nil {
			t.Fatal(err)
		}
		if len(code) != 6 {
			t.Fatalf("code length %q", code)
		}
		for _, digit := range code {
			if digit < '0' || digit > '9' {
				t.Fatalf("non-digit code %q", code)
			}
		}
	}
}

func TestLoginFailuresAreScopedToPeerAndAccount(t *testing.T) {
	sessions := newTestSessions()
	uc := New(&testUsers{user: &User{ID: "user", PasswordHash: password(t, "password")}}, sessions, nil, testTokens{})
	attacker := WithLoginSource(context.Background(), "192.0.2.1")
	victim := WithLoginSource(context.Background(), "192.0.2.2")

	// Five failures against one account exhaust that account's budget, even for
	// the correct password.
	for i := 0; i < loginAccountMax; i++ {
		if _, err := uc.Login(attacker, "user@example.com", "bad"); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("failure %d: %v", i, err)
		}
	}
	if _, err := uc.Login(attacker, "user@example.com", "password"); !errors.Is(err, ErrLimited) {
		t.Fatalf("expected account limit: %v", err)
	}

	// Another peer has its own budget and its own account counter.
	for i := 0; i < 12; i++ {
		if _, err := uc.Login(victim, "user@example.com", "password"); err != nil {
			t.Fatalf("legitimate login %d: %v", i, err)
		}
	}
	if sessions.budget("source:192.0.2.2") != 0 || sessions.budget("account:192.0.2.2|user@example.com") != 0 {
		t.Fatal("successful logins consumed a failure budget")
	}
}

// TestLoginLimitHoldsUnderConcurrency guards the reported bypass: a burst of
// requests all passed the check before any failure was recorded.
func TestLoginLimitHoldsUnderConcurrency(t *testing.T) {
	sessions := newTestSessions()
	uc := New(&testUsers{user: &User{ID: "user", PasswordHash: password(t, "password")}}, sessions, nil, testTokens{})
	ctx := WithLoginSource(context.Background(), "192.0.2.3")

	const attempts = 12
	var guessed, limited int32
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			switch _, err := uc.Login(ctx, "user@example.com", "bad"); {
			case errors.Is(err, ErrLimited):
				atomic.AddInt32(&limited, 1)
			case errors.Is(err, ErrUnauthorized):
				atomic.AddInt32(&guessed, 1)
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()

	if guessed > loginAccountMax {
		t.Fatalf("%d concurrent guesses passed a budget of %d", guessed, loginAccountMax)
	}
	if guessed+limited != attempts {
		t.Fatalf("guessed=%d limited=%d, want %d total", guessed, limited, attempts)
	}
	if guessed != loginAccountMax {
		t.Fatalf("guessed=%d, want exactly %d", guessed, loginAccountMax)
	}
}

// TestLoginBudgetIsNotRefundedByAnotherAccount keeps the earlier bypass closed:
// a successful login to the attacker's own account must not clear the peer
// budget.
func TestLoginBudgetIsNotRefundedByAnotherAccount(t *testing.T) {
	sessions := newTestSessions()
	attackerUser := &User{ID: "attacker", PasswordHash: password(t, "attacker-password")}
	uc := New(&testUsers{user: attackerUser}, sessions, nil, testTokens{})
	ctx := WithLoginSource(context.Background(), "192.0.2.10")

	guesses := 0
	limited := false
	for round := 0; round < loginSourceMax+5 && !limited; round++ {
		_, err := uc.Login(ctx, "victim"+strings.Repeat("x", round)+"@example.com", "guess")
		switch {
		case errors.Is(err, ErrLimited):
			limited = true
			continue
		case errors.Is(err, ErrUnauthorized):
			guesses++
		default:
			t.Fatalf("round %d: %v", round, err)
		}
		if _, err := uc.Login(ctx, "attacker@example.com", "attacker-password"); err != nil {
			if errors.Is(err, ErrLimited) {
				limited = true
				continue
			}
			t.Fatalf("round %d self-login: %v", round, err)
		}
	}
	if !limited {
		t.Fatalf("peer budget was refunded by successful logins: %d guesses never limited", guesses)
	}
	if guesses > loginSourceMax {
		t.Fatalf("allowed %d guesses, want at most %d", guesses, loginSourceMax)
	}
}

func newRefreshingUsecase(t *testing.T) (*Usecase, *testSessions, *testUsers, string, string) {
	t.Helper()
	sid, old := strings.Repeat("s", 43), strings.Repeat("o", 43)
	sessions := newTestSessions()
	sessions.uid, sessions.version = "user-1", 1
	sessions.current[sid] = old
	users := &testUsers{user: &User{ID: "user-1", CredentialVersion: 1}}
	return New(users, sessions, nil, testTokens{}), sessions, users, sid, sid + "." + old
}

// TestRefreshKeepsSessionWhenUserLookupFails guards the reported outage: the
// token was rotated before the user lookup, so a transient failure revoked the
// session and the client's old token could never be replayed.
func TestRefreshKeepsSessionWhenUserLookupFails(t *testing.T) {
	uc, sessions, users, sid, token := newRefreshingUsecase(t)
	ctx := context.Background()
	next := strings.Repeat("n", 43)

	users.err = errors.New("core user service unavailable")
	if _, err := uc.Refresh(ctx, token, next); err == nil {
		t.Fatal("expected the transient error to surface")
	}
	if sessions.current[sid] != strings.Repeat("o", 43) || sessions.revoked[sid] {
		t.Fatal("transient failure consumed the refresh token")
	}

	users.err = nil
	pair, err := uc.Refresh(ctx, token, next)
	if err != nil {
		t.Fatalf("retry after recovery: %v", err)
	}
	if pair.RefreshToken != sid+"."+next {
		t.Fatalf("refresh did not rotate to the client's secret: %q", pair.RefreshToken)
	}
}

// TestRefreshIsIdempotent guards the lost-response case: a retry that repeats
// the same rotation must return the same pair instead of looking like a replay.
func TestRefreshIsIdempotent(t *testing.T) {
	uc, sessions, _, sid, token := newRefreshingUsecase(t)
	ctx := context.Background()
	next := strings.Repeat("n", 43)

	first, err := uc.Refresh(ctx, token, next)
	if err != nil {
		t.Fatal(err)
	}
	second, err := uc.Refresh(ctx, token, next)
	if err != nil {
		t.Fatalf("retry of the same rotation: %v", err)
	}
	if second.RefreshToken != first.RefreshToken || sessions.revoked[sid] {
		t.Fatalf("retry changed the session: %q vs %q", second.RefreshToken, first.RefreshToken)
	}

	// A different secret for a consumed token is still a replay.
	if _, err = uc.Refresh(ctx, token, strings.Repeat("x", 43)); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("replayed token: %v", err)
	}
}

// TestRefreshCannotSkipRotation guards the reported bypass: presenting an
// arbitrary old secret while asking to rotate to the current one must not mint
// access tokens without consuming anything.
func TestRefreshCannotSkipRotation(t *testing.T) {
	uc, sessions, _, sid, token := newRefreshingUsecase(t)
	ctx := context.Background()
	current := strings.Repeat("o", 43)
	forged := sid + "." + strings.Repeat("a", 43)

	if _, err := uc.Refresh(ctx, forged, current); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("forged rotation: %v", err)
	}
	if sessions.revoked[sid] {
		t.Fatal("a forged attempt should not be able to kill the session")
	}
	if sessions.current[sid] != current {
		t.Fatal("forged attempt changed the session")
	}

	// The real holder can still rotate, and the forgery left no marker behind.
	pair, err := uc.Refresh(ctx, token, strings.Repeat("n", 43))
	if err != nil {
		t.Fatalf("legitimate rotation: %v", err)
	}
	if pair.RefreshToken != sid+"."+strings.Repeat("n", 43) {
		t.Fatalf("rotation did not consume the token: %q", pair.RefreshToken)
	}
	if _, err = uc.Refresh(ctx, forged, pair.RefreshToken[len(sid)+1:]); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("forgery after rotation: %v", err)
	}
}

func TestRefreshRejectsReusedSecret(t *testing.T) {
	uc, _, _, _, token := newRefreshingUsecase(t)
	if _, err := uc.Refresh(context.Background(), token, strings.Repeat("o", 43)); !errors.Is(err, ErrInvalid) {
		t.Fatalf("rotating to the same secret: %v", err)
	}
}

func TestLogoutRevokesRotatedSession(t *testing.T) {
	uc, sessions, _, sid, token := newRefreshingUsecase(t)
	ctx := context.Background()
	// Another tab rotates the session first.
	if _, err := uc.Refresh(ctx, token, strings.Repeat("n", 43)); err != nil {
		t.Fatal(err)
	}
	// Logging out with the stale token must still end the session.
	if err := uc.Logout(ctx, token); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if !sessions.revoked[sid] {
		t.Fatal("logout left the rotated session alive")
	}
	if err := uc.Logout(ctx, token); err != nil {
		t.Fatalf("logout must be idempotent: %v", err)
	}
}

func TestLogoutIgnoresUnknownSecret(t *testing.T) {
	uc, sessions, _, sid, token := newRefreshingUsecase(t)
	// Knowing the session id is not enough to end somebody's session.
	if err := uc.Logout(context.Background(), sid+"."+strings.Repeat("q", 43)); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if sessions.revoked[sid] {
		t.Fatal("an unknown secret ended the session")
	}
	if _, err := uc.Refresh(context.Background(), token, strings.Repeat("n", 43)); err != nil {
		t.Fatalf("session should still work: %v", err)
	}
}

func TestUserSentinelErrorCodes(t *testing.T) {
	if !ke.IsNotFound(ErrNotFound) {
		t.Fatal("missing user must be not found")
	}
	if !ke.IsConflict(ErrConflict) {
		t.Fatal("conflict must use conflict code")
	}
}

// quotaSessions models the fixed-window counters behind Allow/RefundAllow.
type quotaSessions struct {
	*testSessions
	mu     sync.Mutex
	counts map[string]int
}

func newQuotaSessions() *quotaSessions {
	return &quotaSessions{testSessions: newTestSessions(), counts: map[string]int{}}
}

func (s *quotaSessions) Allow(_ context.Context, key string, max int, _ time.Duration) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counts[key]++
	return s.counts[key] <= max, nil
}

func (s *quotaSessions) RefundAllow(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.counts[key]--; s.counts[key] <= 0 {
		delete(s.counts, key)
	}
	return nil
}

func (s *quotaSessions) count(key string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.counts[key]
}

func TestLoginRefundsAttemptWhenDirectoryFails(t *testing.T) {
	users := &testUsers{err: errors.New("postgres down")}
	uc := New(users, newTestSessions(), nil, testTokens{})
	ctx := WithLoginSource(context.Background(), "10.0.0.1")
	for i := 0; i < loginAccountMax; i++ {
		if _, err := uc.Login(ctx, "a@example.com", "correct-password"); err == nil {
			t.Fatalf("attempt %d: expected directory error", i)
		}
	}
	// The directory recovers before the window ends: a correct password must
	// still be admitted instead of inheriting the reserved attempts.
	users.err = nil
	users.user = &User{ID: "u1", Email: "a@example.com", PasswordHash: password(t, "correct-password")}
	if _, err := uc.Login(ctx, "a@example.com", "correct-password"); err != nil {
		t.Fatalf("login after directory recovery: %v", err)
	}
}

func TestResetPasswordClearsLoginFailures(t *testing.T) {
	sessions := newTestSessions()
	users := &testUsers{user: &User{ID: "u1", Email: "a@example.com", PasswordHash: password(t, "old-password")}}
	uc := New(users, sessions, nil, testTokens{})
	ctx := WithLoginSource(context.Background(), "10.0.0.1")
	for i := 0; i < loginAccountMax; i++ {
		if _, err := uc.Login(ctx, "a@example.com", "wrong-password"); !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	sessions.code = true
	if err := uc.ResetPassword(ctx, "a@example.com", "123456", "new-password"); err != nil {
		t.Fatal(err)
	}
	users.user.PasswordHash = password(t, "new-password")
	if _, err := uc.Login(ctx, "a@example.com", "new-password"); err != nil {
		t.Fatalf("login after password reset: %v", err)
	}
}

func TestSendCodeRefundsQuotaWhenDeliveryFails(t *testing.T) {
	sessions := newQuotaSessions()
	mailer := &capturedMail{err: errors.New("rabbitmq down")}
	uc := New(&testUsers{}, sessions, mailer, testTokens{})
	uc.verificationCode = func() (string, error) { return "123456", nil }
	ctx := WithLoginSource(context.Background(), "10.0.0.1")
	if err := uc.SendCode(ctx, "a@example.com", "register"); err == nil {
		t.Fatal("expected delivery error")
	}
	if got := sessions.count("send:a@example.com"); got != 0 {
		t.Fatalf("address quota spent on failed delivery: %d", got)
	}
	if got := sessions.count("send-source:10.0.0.1"); got != 0 {
		t.Fatalf("source quota spent on failed delivery: %d", got)
	}
}

func TestSendCodeLimitsVerificationMailPerSource(t *testing.T) {
	sessions := newQuotaSessions()
	uc := New(&testUsers{}, sessions, &capturedMail{}, testTokens{})
	uc.verificationCode = func() (string, error) { return "123456", nil }
	ctx := WithLoginSource(context.Background(), "10.0.0.1")
	for i := 0; i < sendSourceMax; i++ {
		if err := uc.SendCode(ctx, fmt.Sprintf("user%d@example.com", i), "register"); err != nil {
			t.Fatalf("send %d: %v", i, err)
		}
	}
	if err := uc.SendCode(ctx, "another@example.com", "register"); !errors.Is(err, ErrLimited) {
		t.Fatalf("want ErrLimited once the source cap is reached, got %v", err)
	}
}

func TestRegisterRestoresCodeWhenCreateFails(t *testing.T) {
	sessions := &codeSessions{testSessions: newTestSessions(), codes: map[string]string{}}
	users := &testUsers{}
	uc := New(users, sessions, &capturedMail{}, testTokens{})
	uc.verificationCode = func() (string, error) { return "654321", nil }
	ctx := context.Background()
	if err := uc.SendCode(ctx, "a@example.com", "register"); err != nil {
		t.Fatal(err)
	}
	users.err = errors.New("postgres down")
	if _, err := uc.Register(ctx, "a@example.com", "password123", "654321", "Test"); err == nil {
		t.Fatal("expected create error")
	}
	users.err = nil
	users.user = &User{ID: "u1", Email: "a@example.com"}
	if _, err := uc.Register(ctx, "a@example.com", "password123", "654321", "Test"); err != nil {
		t.Fatalf("retry with restored code: %v", err)
	}
}

func TestChangePasswordRejectsWrongCurrentPassword(t *testing.T) {
	users := &testUsers{user: &User{ID: "u1", PasswordHash: password(t, "current-password")}}
	uc := New(users, newTestSessions(), nil, testTokens{})

	err := uc.ChangePassword(context.Background(), "u1", "wrong-password", "new-password")
	if !errors.Is(err, ErrPasswordMismatch) {
		t.Fatalf("want ErrPasswordMismatch, got %v", err)
	}
	if errors.Is(err, ErrUnauthorized) {
		t.Fatal("a wrong current password must not look like an expired session")
	}
	if users.setPasswordCalls != 0 {
		t.Fatalf("stored password after a wrong attempt: %d writes", users.setPasswordCalls)
	}
}

func TestChangePasswordRejectsUnchangedPassword(t *testing.T) {
	users := &testUsers{user: &User{ID: "u1", PasswordHash: password(t, "current-password")}}
	uc := New(users, newTestSessions(), nil, testTokens{})

	err := uc.ChangePassword(context.Background(), "u1", "current-password", "current-password")
	if !errors.Is(err, ErrPasswordUnchanged) {
		t.Fatalf("want ErrPasswordUnchanged, got %v", err)
	}
	if users.setPasswordCalls != 0 {
		t.Fatalf("stored password for an unchanged value: %d writes", users.setPasswordCalls)
	}
}

func TestChangePasswordWritesAndRevokesSessions(t *testing.T) {
	users := &testUsers{user: &User{ID: "u1", PasswordHash: password(t, "current-password")}}
	sessions := newTestSessions()
	uc := New(users, sessions, nil, testTokens{})
	var stored string
	uc.hashPassword = func(p string) (string, error) {
		stored = p
		return "new-hash", nil
	}

	if err := uc.ChangePassword(context.Background(), "u1", "current-password", "new-password"); err != nil {
		t.Fatal(err)
	}
	if stored != "new-password" || users.setPasswordCalls != 1 {
		t.Fatalf("stored %q with %d writes", stored, users.setPasswordCalls)
	}
	if len(sessions.revokeAll) != 1 || sessions.revokeAll[0] != "u1" {
		t.Fatalf("refresh sessions not revoked: %v", sessions.revokeAll)
	}
}

func TestResetPasswordRestoresCodeWhenWriteFails(t *testing.T) {
	sessions := &codeSessions{testSessions: newTestSessions(), codes: map[string]string{}}
	users := &testUsers{user: &User{ID: "u1", Email: "a@example.com"}, err: errors.New("postgres down")}
	uc := New(users, sessions, &capturedMail{}, testTokens{})
	uc.verificationCode = func() (string, error) { return "654321", nil }
	uc.hashPassword = func(string) (string, error) { return "hash", nil }
	ctx := context.Background()
	if err := uc.SendCode(ctx, "a@example.com", "reset"); err != nil {
		t.Fatal(err)
	}
	if err := uc.ResetPassword(ctx, "a@example.com", "654321", "new-password"); err == nil {
		t.Fatal("expected directory error")
	}
	users.err = nil
	if err := uc.ResetPassword(ctx, "a@example.com", "654321", "new-password"); err != nil {
		t.Fatalf("retry with restored code: %v", err)
	}
}

func TestFailedResendPreservesPreviousCode(t *testing.T) {
	s := &codeSessions{testSessions: newTestSessions(), codes: map[string]string{}}
	m := &capturedMail{}
	u := New(&testUsers{}, s, m, testTokens{})
	code := "111111"
	u.verificationCode = func() (string, error) { return code, nil }
	send := func() error { return u.SendCode(t.Context(), "a@example.com", "register") }
	if err := send(); err != nil {
		t.Fatal(err)
	}
	m.err = errors.New("broker offline")
	code = "222222"
	if !errors.Is(send(), m.err) {
		t.Fatal("missing simulated error")
	}
	if s.codes["register:a@example.com"] != "111111" {
		t.Error("MAIL: failed resend invalidated previously delivered code")
	}
}

type confirmationLost struct{ error }

func (confirmationLost) DeliveryUncertain() bool { return true }

func TestUncertainSendKeepsPossiblyDeliveredCode(t *testing.T) {
	const key = "register:a@example.com"
	s := &codeSessions{testSessions: newTestSessions(), codes: map[string]string{key: "111111"}}
	m := &capturedMail{err: confirmationLost{context.DeadlineExceeded}}
	u := New(&testUsers{}, s, m, testTokens{})
	u.verificationCode = func() (string, error) { return "222222", nil }
	if err := u.SendCode(t.Context(), "a@example.com", "register"); err == nil || s.codes[key] != "222222" {
		t.Fatalf("uncertain delivery: %v", err)
	}
}

func TestRollbackPreservesNewerCode(t *testing.T) {
	s := &codeSessions{testSessions: newTestSessions(), codes: map[string]string{"register:a@example.com": "111111"}}
	u := New(&testUsers{}, s, &capturedMail{}, testTokens{})
	u.verificationCode = func() (string, error) { return "222222", nil }
	stop := errors.New("simulated failure")
	u.hashPassword = func(string) (string, error) {
		if err := u.SendCode(t.Context(), "a@example.com", "register"); err != nil {
			t.Fatal(err)
		}
		return "", stop
	}
	if _, err := u.Register(t.Context(), "a@example.com", "password", "111111", "a"); !errors.Is(err, stop) {
		t.Fatal(err)
	}
	if s.codes["register:a@example.com"] != "222222" {
		t.Error("RESTORE: stale rollback replaced latest delivered code")
	}
}

type unavailableRevoke struct{ *testSessions }

func (s unavailableRevoke) RevokeAll(context.Context, string) error {
	return errors.New("redis unavailable")
}
func TestPasswordUpdateSurvivesRevokeFailure(t *testing.T) {
	users := &testUsers{user: &User{ID: "u", PasswordHash: password(t, "password")}}
	u := New(users, unavailableRevoke{newTestSessions()}, nil, testTokens{})
	u.hashPassword = func(string) (string, error) { return "updated", nil }
	err := u.ChangePassword(t.Context(), "u", "password", "changedpw")
	if users.setPasswordCalls != 1 {
		t.Fatal("write not reached")
	}
	if err != nil {
		t.Errorf("PASSWORD: write succeeded, response still failed: %v", err)
	}
}

type cleanupProbe struct {
	*testSessions
	called bool
	t      *testing.T
}

func (s *cleanupProbe) RevokeAll(ctx context.Context, id string) error {
	s.called = true
	deadline, ok := ctx.Deadline()
	if ctx.Err() != nil || !ok || time.Until(deadline) > 2*time.Second {
		s.t.Error("expected live cleanup context with a short deadline")
	}
	return nil
}

func TestCleanupSurvivesRequestCancellation(t *testing.T) {
	sessions := &cleanupProbe{testSessions: newTestSessions(), t: t}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	New(&testUsers{}, sessions, nil, testTokens{}).cleanupSessions(ctx, "user")
	if !sessions.called {
		t.Fatal("cleanup not attempted")
	}
}
