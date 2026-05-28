package authredirect

import "testing"

func TestValidateAndBuildCallback(t *testing.T) {
	allowed := []string{"localhost", "myapp.com"}

	u, err := Validate("http://localhost:3000/dashboard", allowed)
	if err != nil {
		t.Fatal(err)
	}

	got := BuildCallback(u, "jwt-token", "state-1")
	want := "http://localhost:3000/dashboard?state=state-1&token=jwt-token"
	if got != want && got != "http://localhost:3000/dashboard?token=jwt-token&state=state-1" {
		t.Fatalf("unexpected callback URL: %s", got)
	}
}

func TestValidateRejectsUnknownHost(t *testing.T) {
	_, err := Validate("https://evil.com/page", []string{"localhost"})
	if err == nil {
		t.Fatal("expected error")
	}
}
