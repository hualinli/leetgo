package service_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	v1 "github.com/hualinli/leetgo/api/auth/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/types/known/emptypb"
)

// Run only against disposable dependencies: this creates a user and sends mail tasks.
func TestHTTPAndGRPCAuthFlow(t *testing.T) {
	base := os.Getenv("LEETGO_TEST_API_HTTP")
	grpcAddr := os.Getenv("LEETGO_TEST_API_GRPC")
	mailLog := os.Getenv("LEETGO_TEST_MAIL_LOG")
	if base == "" || grpcAddr == "" || mailLog == "" {
		t.Skip("disposable API addresses and simulated mail log are required")
	}
	request := func(method, path string, body any, token string, want int) map[string]any {
		t.Helper()
		var in io.Reader
		if body != nil {
			b, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			in = bytes.NewReader(b)
		}
		req, err := http.NewRequest(method, base+path, in)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		client := &http.Client{Timeout: 10 * time.Second}
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != want {
			t.Fatalf("%s %s: got %d want %d: %s", method, path, res.StatusCode, want, data)
		}
		out := map[string]any{}
		if len(data) > 0 {
			if err = json.Unmarshal(data, &out); err != nil {
				t.Fatal(err)
			}
		}
		return out
	}
	email := fmt.Sprintf("test-%s@example.com", uuid.NewString())
	sendStarted := time.Now()
	sent := request("POST", "/v1/auth/verification-code", map[string]any{"email": email, "purpose": 1}, "", 200)
	if len(sent) != 0 {
		t.Fatalf("verification response must not disclose a code: %v", sent)
	}
	registerCode := awaitSimulatedMail(t, mailLog, email, "register")
	if elapsed := time.Since(sendStarted); elapsed < 10*time.Second {
		t.Fatalf("simulated mail arrived too early: %v", elapsed)
	}
	wrongCode := "999999"
	if registerCode == wrongCode {
		wrongCode = "000000"
	}
	request("POST", "/v1/auth/register", map[string]any{"email": email, "nickname": "Tester", "password": "passphrase1", "code": wrongCode}, "", 401)
	tokens := request("POST", "/v1/auth/register", map[string]any{"email": email, "nickname": "Tester", "password": "passphrase1", "code": registerCode}, "", 200)
	access, ok := tokens["accessToken"].(string)
	if !ok {
		t.Fatalf("missing access token: %v", tokens)
	}
	refresh, ok := tokens["refreshToken"].(string)
	if !ok {
		t.Fatalf("missing refresh token: %v", tokens)
	}
	request("GET", "/v1/users/me", nil, "", 401)
	me := request("PATCH", "/v1/users/me", map[string]any{"nickname": "Updated", "updateMask": "nickname"}, access, 200)
	if me["nickname"] != "Updated" {
		t.Fatalf("unexpected profile: %v", me)
	}
	conn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(metadata.AppendToOutgoingContext(context.Background(), "authorization", "Bearer "+access), 5*time.Second)
	defer cancel()
	profile, err := v1.NewAuthServiceClient(conn).GetMe(ctx, &emptypb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	if profile.GetNickname() != "Updated" {
		t.Fatalf("grpc profile: %v", profile)
	}
	nextSecret := strings.Repeat("n", 43)
	next := request("POST", "/v1/auth/refresh", map[string]any{"refreshToken": refresh, "nextSecret": nextSecret}, "", 200)["refreshToken"].(string)
	// Repeating the same rotation is a retry, not a replay.
	if got := request("POST", "/v1/auth/refresh", map[string]any{"refreshToken": refresh, "nextSecret": nextSecret}, "", 200)["refreshToken"]; got != next {
		t.Fatalf("idempotent refresh returned %v, want %v", got, next)
	}
	// A different secret for the consumed token is a replay and revokes the session.
	request("POST", "/v1/auth/refresh", map[string]any{"refreshToken": refresh, "nextSecret": strings.Repeat("x", 43)}, "", 401)
	request("POST", "/v1/auth/refresh", map[string]any{"refreshToken": next, "nextSecret": strings.Repeat("y", 43)}, "", 401)
	login := request("POST", "/v1/auth/login", map[string]any{"email": email, "password": "passphrase1"}, "", 200)
	refresh = login["refreshToken"].(string)
	sent = request("POST", "/v1/auth/verification-code", map[string]any{"email": email, "purpose": 2}, "", 200)
	if len(sent) != 0 {
		t.Fatalf("reset verification response must not disclose a code: %v", sent)
	}
	resetCode := awaitSimulatedMail(t, mailLog, email, "reset")
	request("POST", "/v1/auth/reset-password", map[string]any{"email": email, "newPassword": "passphrase2", "code": resetCode}, "", 200)
	request("POST", "/v1/auth/refresh", map[string]any{"refreshToken": refresh, "nextSecret": strings.Repeat("z", 43)}, "", 401)
	request("POST", "/v1/auth/login", map[string]any{"email": email, "password": "passphrase1"}, "", 401)
	fresh := request("POST", "/v1/auth/login", map[string]any{"email": email, "password": "passphrase2"}, "", 200)
	refresh = fresh["refreshToken"].(string)
	request("POST", "/v1/auth/logout", map[string]any{"refreshToken": refresh}, "", 200)
	request("POST", "/v1/auth/refresh", map[string]any{"refreshToken": refresh, "nextSecret": strings.Repeat("w", 43)}, "", 401)
}

// The fake worker is started separately with stdout redirected to a test log.
func awaitSimulatedMail(t *testing.T, path, email, purpose string) string {
	t.Helper()
	deadline := time.Now().Add(45 * time.Second)
	for time.Now().Before(deadline) {
		contents, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			t.Fatalf("read simulated mail log: %v", err)
		}
		for _, line := range bytes.Split(contents, []byte("\n")) {
			var event struct {
				Event   string `json:"event"`
				Email   string `json:"email"`
				Purpose string `json:"purpose"`
				Code    string `json:"code"`
			}
			if json.Unmarshal(line, &event) == nil && event.Event == "simulated_email_delivered" && event.Email == email && event.Purpose == purpose {
				if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(event.Code) {
					t.Fatal("simulated email contained an invalid verification code")
				}
				return event.Code
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for simulated %s email", purpose)
	return ""
}
