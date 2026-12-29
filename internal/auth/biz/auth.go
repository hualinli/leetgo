package biz

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/mail"
	"strings"
	"time"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	v1 "github.com/hualinli/leetgo/api/auth/v1"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalid      = kerrors.BadRequest(v1.ErrorReason_AUTH_INVALID_ARGUMENT.String(), "invalid request")
	ErrUnauthorized = kerrors.Unauthorized(v1.ErrorReason_AUTH_UNAUTHENTICATED.String(), "invalid credentials")
	ErrLimited      = kerrors.New(429, v1.ErrorReason_AUTH_RATE_LIMITED.String(), "too many requests")
	ErrEmailExists  = kerrors.Conflict(v1.ErrorReason_AUTH_EMAIL_EXISTS.String(), "email already registered")
	ErrNotFound     = kerrors.NotFound(v1.ErrorReason_AUTH_USER_NOT_FOUND.String(), "user not found")
	ErrConflict     = kerrors.Conflict(v1.ErrorReason_AUTH_EMAIL_EXISTS.String(), "user already exists")
	// A wrong current password is a rejected input, not an expired session:
	// keeping it out of 401 stops clients from refreshing and replaying the
	// request, and lets them show a field-level message.
	ErrPasswordMismatch  = kerrors.BadRequest(v1.ErrorReason_AUTH_PASSWORD_MISMATCH.String(), "current password is incorrect")
	ErrPasswordUnchanged = kerrors.BadRequest(v1.ErrorReason_AUTH_PASSWORD_UNCHANGED.String(), "new password must differ from current")
	ErrInvalidSession    = errors.New("invalid session")
	ErrAdminRequired     = kerrors.Forbidden(v1.ErrorReason_AUTH_ADMIN_REQUIRED.String(), "administrator role required")
)

type User struct {
	ID, Email, Nickname, AvatarURL, PasswordHash string
	CreatedAt, UpdatedAt                         time.Time
	CredentialVersion                            int64
	Role                                         string
}
type UserUpdate struct{ Nickname, AvatarURL *string }
type Users interface {
	Create(context.Context, User) (*User, error)
	ByEmail(context.Context, string) (*User, error)
	ByID(context.Context, string) (*User, error)
	Update(context.Context, string, UserUpdate) (*User, error)
	SetPassword(context.Context, string, string) error
}

// CodeRollback 仅在验证码仍属于本次操作时恢复其原状态和到期时间。
type CodeRollback func(context.Context) error

type Sessions interface {
	Create(context.Context, string, string, string, int64, time.Duration) error
	Lookup(context.Context, string) (string, int64, error)
	Rotate(context.Context, string, string, string, time.Duration) (string, int64, error)
	RevokeSession(context.Context, string, string) error
	RevokeAll(context.Context, string) error
	PutCode(context.Context, string, string, time.Duration) (CodeRollback, error)
	ConsumeCode(context.Context, string, string) (CodeRollback, error)
	Allow(context.Context, string, int, time.Duration) (bool, error)
	RefundAllow(context.Context, string) error
	ReserveLogin(context.Context, string, string, int, int, time.Duration) (bool, error)
	RefundLogin(context.Context, string, string) error
	ClearLoginFailures(context.Context, string, string) error
}
type Mailer interface {
	Enqueue(context.Context, string, string, string) error
}
type Tokens interface {
	Sign(string, time.Duration) (string, time.Time, error)
	Verify(string) (string, error)
}
type TokenPair struct {
	AccessToken, RefreshToken string
	AccessExpiresAt           time.Time
}
type LoginResult struct {
	Tokens  *TokenPair
	IsAdmin bool
}

const adminRole = "admin"

type Usecase struct {
	users                 Users
	sessions              Sessions
	mailer                Mailer
	tokens                Tokens
	accessTTL, refreshTTL time.Duration
	hashPassword          func(string) (string, error)
	verificationCode      func() (string, error)
}

// loginWindow is how long a failed login keeps counting against a source or an
// account.
const loginWindow = 15 * time.Minute

const (
	// loginSourceMax caps attempts per connection peer. A login that succeeds
	// refunds its own attempt, so this bounds failures; it is never reset
	// wholesale, otherwise one working account would be a reset button.
	loginSourceMax = 20
	// loginAccountMax caps attempts per peer and target account; a successful
	// login refunds the account's budget because those failures were its own.
	loginAccountMax = 5
	// sendSourceMax caps verification emails per source per hour. The
	// per-address cap below protects an individual inbox; this one stops a
	// script from making the platform mail an unlimited number of different
	// addresses. It is high enough for shared NAT and repeated test runs.
	sendSourceMax = 60
	// codeTTL is how long a verification code stays valid.
	codeTTL = 10 * time.Minute
)

func New(users Users, sessions Sessions, mailer Mailer, tokens Tokens) *Usecase {
	return &Usecase{users: users, sessions: sessions, mailer: mailer, tokens: tokens, accessTTL: 15 * time.Minute, refreshTTL: 30 * 24 * time.Hour, hashPassword: passwordHash, verificationCode: newVerificationCode}
}

// newVerificationCode uses rejection sampling to produce a uniformly random
// six-digit code, retaining leading zeroes.
func newVerificationCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}
func emailAddress(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || len(s) > 254 {
		return "", ErrInvalid
	}
	return s, nil
}
func passwordHash(p string) (string, error) {
	if len(p) < 8 || len(p) > 72 {
		return "", ErrInvalid
	}
	b, err := bcrypt.GenerateFromPassword([]byte(p), bcrypt.DefaultCost)
	return string(b), err
}
func random() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
func (u *Usecase) limited(ctx context.Context, key string, max int, ttl time.Duration) error {
	ok, err := u.sessions.Allow(ctx, key, max, ttl)
	if err != nil {
		return err
	}
	if !ok {
		return ErrLimited
	}
	return nil
}

// refundAllow gives back one unit of a fixed-window quota after work charged up
// front failed for a reason unrelated to the caller.
func (u *Usecase) refundAllow(ctx context.Context, keys ...string) {
	for _, key := range keys {
		_ = u.sessions.RefundAllow(ctx, key)
	}
}

func rollbackCode(ctx context.Context, undo CodeRollback) {
	if undo == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	if err := undo(ctx); err != nil {
		slog.Warn("verification code rollback failed", "err", err)
	}
}

// SendCode stores a verification code and queues an email for delivery.
func (u *Usecase) SendCode(ctx context.Context, email, purpose string) error {
	email, err := emailAddress(email)
	if err != nil {
		return err
	}
	if purpose != "register" && purpose != "reset" {
		return ErrInvalid
	}
	sourceKey := "send-source:" + loginSource(ctx)
	if err = u.limited(ctx, sourceKey, sendSourceMax, time.Hour); err != nil {
		return err
	}
	if purpose == "register" {
		_, lookupErr := u.users.ByEmail(ctx, email)
		switch {
		case lookupErr == nil:
			return ErrEmailExists
		case !errors.Is(lookupErr, ErrNotFound):
			u.refundAllow(ctx, sourceKey)
			return lookupErr
		}
	}
	addressKey := "send:" + email
	if err = u.limited(ctx, addressKey, 5, time.Hour); err != nil {
		return err
	}
	code, err := u.verificationCode()
	if err != nil {
		u.refundAllow(ctx, sourceKey, addressKey)
		return err
	}
	undo, err := u.sessions.PutCode(ctx, purpose+":"+email, code, codeTTL)
	if err != nil {
		u.refundAllow(ctx, sourceKey, addressKey)
		return err
	}
	if err = u.mailer.Enqueue(ctx, email, purpose, code); err != nil {
		// 确认丢失时邮件可能已经送达，保留新码和本次发送额度占用。
		var uncertain interface{ DeliveryUncertain() bool }
		if errors.As(err, &uncertain) && uncertain.DeliveryUncertain() {
			return err
		}
		rollbackCode(ctx, undo)
		u.refundAllow(ctx, sourceKey, addressKey)
		return err
	}
	return nil
}
func (u *Usecase) Register(ctx context.Context, email, password, code, nickname string) (*TokenPair, error) {
	email, err := emailAddress(email)
	if err != nil {
		return nil, err
	}
	if len(password) < 8 || len(password) > 72 {
		return nil, ErrInvalid
	}
	if err = u.limited(ctx, "register:"+email, 10, 15*time.Minute); err != nil {
		return nil, err
	}
	undo, err := u.sessions.ConsumeCode(ctx, "register:"+email, code)
	if err != nil {
		u.refundAllow(ctx, "register:"+email)
		return nil, err
	}
	if undo == nil {
		return nil, ErrUnauthorized
	}
	hash, err := u.hashPassword(password)
	if err != nil {
		rollbackCode(ctx, undo)
		u.refundAllow(ctx, "register:"+email)
		return nil, err
	}
	user, err := u.users.Create(ctx, User{Email: email, Nickname: nickname, PasswordHash: hash})
	if errors.Is(err, ErrConflict) {
		return nil, ErrUnauthorized
	}
	if err != nil {
		// The directory was unavailable, not the caller: keep the code usable
		// and give the attempt back.
		rollbackCode(ctx, undo)
		u.refundAllow(ctx, "register:"+email)
		return nil, err
	}
	pair, err := u.newSession(ctx, user)
	if err != nil {
		u.refundAllow(ctx, "register:"+email)
		return nil, err
	}
	return pair, nil
}

type loginSourceKey struct{}

// WithLoginSource attaches the resolved login source: the connection peer, or
// the client address reported by a configured trusted proxy. Never pass a
// forwarded header value that has not been validated by the transport layer.
func WithLoginSource(ctx context.Context, source string) context.Context {
	return context.WithValue(ctx, loginSourceKey{}, source)
}
func loginSource(ctx context.Context) string {
	source, _ := ctx.Value(loginSourceKey{}).(string)
	if source == "" {
		return "unknown"
	}
	return source
}

func (u *Usecase) Login(ctx context.Context, email, password string) (*LoginResult, error) {
	email, err := emailAddress(email)
	if err != nil {
		return nil, ErrUnauthorized
	}
	source := loginSource(ctx)
	// Spend the attempt before checking the password: a check-then-record pair
	// would let a burst of concurrent requests all pass while the counter is
	// still zero.
	allowed, err := u.sessions.ReserveLogin(ctx, source, email, loginSourceMax, loginAccountMax, loginWindow)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrLimited
	}
	user, err := u.users.ByEmail(ctx, email)
	if errors.Is(err, ErrNotFound) { // Use a valid dummy hash to reduce timing differences.
		_ = bcrypt.CompareHashAndPassword([]byte("$2a$10$7EqJtq98hPqEX7fNZaFWoO5u/wC4qkDO67y6Cnxu6q7s6YxMH7ggi"), []byte(password))
		return nil, ErrUnauthorized
	}
	if err != nil {
		// The directory failed, not the credential: return the reserved attempt
		// so a recovered backend does not leave a correct login rate-limited.
		_ = u.sessions.RefundLogin(ctx, source, email)
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, ErrUnauthorized
	}
	// Refund the successful attempt: the account's failures were its own typos,
	// while the peer budget stays spent so an attacker cannot start over with a
	// login to a different account they control.
	if err = u.sessions.RefundLogin(ctx, source, email); err != nil {
		return nil, err
	}
	tokens, err := u.newSession(ctx, user)
	if err != nil {
		return nil, err
	}
	return &LoginResult{Tokens: tokens, IsAdmin: user.Role == adminRole}, nil
}
func (u *Usecase) newSession(ctx context.Context, user *User) (*TokenPair, error) {
	sid, err := random()
	if err != nil {
		return nil, err
	}
	secret, err := random()
	if err != nil {
		return nil, err
	}
	access, expires, err := u.tokens.Sign(user.ID, u.accessTTL)
	if err != nil {
		return nil, err
	}
	if err = u.sessions.Create(ctx, sid, user.ID, secret, user.CredentialVersion, u.refreshTTL); err != nil {
		return nil, err
	}
	return &TokenPair{access, sid + "." + secret, expires}, nil
}
func splitToken(token string) (string, string, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 || !validSecret(parts[0]) || !validSecret(parts[1]) {
		return "", "", ErrUnauthorized
	}
	return parts[0], parts[1], nil
}

// validSecret reports whether s is a 32-byte base64url secret as issued to
// clients.
func validSecret(s string) bool {
	if len(s) != 43 {
		return false
	}
	for _, r := range s {
		if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}

// Refresh rotates the refresh token to the next secret chosen by the client.
// Everything that can fail transiently runs before the rotation: rotating
// consumes the token the client still holds, so a failure afterwards would log
// the user out for good instead of being retryable. Because the client sends the
// secret it rotates to, repeating the same pair is not a replay: a retry after a
// lost response, or a second tab that raced the lease, gets the same result.
func (u *Usecase) Refresh(ctx context.Context, token, nextSecret string) (*TokenPair, error) {
	sid, old, err := splitToken(token)
	if err != nil {
		return nil, err
	}
	if !validSecret(nextSecret) || nextSecret == old {
		return nil, ErrInvalid
	}
	id, version, err := u.sessions.Lookup(ctx, sid)
	if errors.Is(err, ErrInvalidSession) {
		return nil, ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}
	user, err := u.users.ByID(ctx, id)
	if errors.Is(err, ErrNotFound) {
		_ = u.sessions.RevokeSession(ctx, sid, old)
		return nil, ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}
	if user.CredentialVersion != version {
		_ = u.sessions.RevokeSession(ctx, sid, old)
		return nil, ErrUnauthorized
	}
	access, expires, err := u.tokens.Sign(id, u.accessTTL)
	if err != nil {
		return nil, err
	}
	if _, _, err = u.sessions.Rotate(ctx, sid, old, nextSecret, u.refreshTTL); err != nil {
		if errors.Is(err, ErrInvalidSession) {
			return nil, ErrUnauthorized
		}
		return nil, err
	}
	return &TokenPair{access, sid + "." + nextSecret, expires}, nil
}

// Logout revokes the session the token belongs to, by id rather than by secret:
// another tab may have rotated the secret while this request was in flight, and
// a logout must not leave a live session behind. An unknown session is already
// logged out, so logout stays idempotent.
func (u *Usecase) Logout(ctx context.Context, token string) error {
	sid, secret, err := splitToken(token)
	if err != nil {
		return err
	}
	return u.sessions.RevokeSession(ctx, sid, secret)
}
func (u *Usecase) ResetPassword(ctx context.Context, email, code, password string) error {
	email, err := emailAddress(email)
	if err != nil {
		return err
	}
	if len(password) < 8 || len(password) > 72 {
		return ErrInvalid
	}
	if err = u.limited(ctx, "reset:"+email, 10, 15*time.Minute); err != nil {
		return err
	}
	undo, err := u.sessions.ConsumeCode(ctx, "reset:"+email, code)
	if err != nil {
		u.refundAllow(ctx, "reset:"+email)
		return err
	}
	if undo == nil {
		return ErrUnauthorized
	}
	user, err := u.users.ByEmail(ctx, email)
	if errors.Is(err, ErrNotFound) {
		return ErrUnauthorized
	}
	if err != nil {
		rollbackCode(ctx, undo)
		u.refundAllow(ctx, "reset:"+email)
		return err
	}
	hash, err := u.hashPassword(password)
	if err != nil {
		rollbackCode(ctx, undo)
		u.refundAllow(ctx, "reset:"+email)
		return err
	}
	if err = u.users.SetPassword(ctx, user.ID, hash); err != nil {
		rollbackCode(ctx, undo)
		u.refundAllow(ctx, "reset:"+email)
		return err
	}
	// The mailbox owner just proved control and chose a new password; failures
	// against the old one must not keep this source locked out.
	_ = u.sessions.ClearLoginFailures(ctx, loginSource(ctx), email)
	u.cleanupSessions(ctx, user.ID)
	return nil
}
func (u *Usecase) ChangePassword(ctx context.Context, id, old, password string) error {
	if len(password) < 8 || len(password) > 72 {
		return ErrInvalid
	}
	if err := u.limited(ctx, "change:"+id, 10, 15*time.Minute); err != nil {
		return err
	}
	user, err := u.users.ByID(ctx, id)
	if err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(old)) != nil {
		return ErrPasswordMismatch
	}
	// old just verified against the stored hash, and bcrypt only considers the
	// first 72 bytes, so compare the new password with that effective value
	// instead of paying for a second bcrypt call.
	effectiveOld := old
	if len(effectiveOld) > 72 {
		effectiveOld = effectiveOld[:72]
	}
	if password == effectiveOld {
		return ErrPasswordUnchanged
	}
	hash, err := u.hashPassword(password)
	if err != nil {
		return err
	}
	if err = u.users.SetPassword(ctx, id, hash); err != nil {
		return err
	}
	u.cleanupSessions(ctx, id)
	return nil
}
func (u *Usecase) Verify(token string) (string, error) {
	id, err := u.tokens.Verify(token)
	if err != nil {
		return "", ErrUnauthorized
	}
	return id, nil
}

func (u *Usecase) RequireAdmin(ctx context.Context, id string) error {
	user, err := u.users.ByID(ctx, id)
	if errors.Is(err, ErrNotFound) {
		return ErrUnauthorized
	}
	if err != nil {
		return err
	}
	if user.Role != adminRole {
		return ErrAdminRequired
	}
	return nil
}

func (u *Usecase) Me(ctx context.Context, id string) (*User, error) { return u.users.ByID(ctx, id) }
func (u *Usecase) UpdateMe(ctx context.Context, id string, update UserUpdate) (*User, error) {
	return u.users.Update(ctx, id, update)
}

// 密码写入已同步递增 credential_version，旧会话刷新会被拒绝。
func (u *Usecase) cleanupSessions(ctx context.Context, id string) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	if err := u.sessions.RevokeAll(ctx, id); err != nil {
		slog.Warn("password updated but refresh session cleanup failed", "err", err)
	}
}
