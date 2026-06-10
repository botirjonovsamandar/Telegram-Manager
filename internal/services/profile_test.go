package services

import (
	"os"
	"strings"
	"testing"
	"time"

	"tgmanager/internal/models"
)

func TestCreateProfileByPhoneDraft(t *testing.T) {
	env := newTestEnv(t)

	p1 := mustCreateProfile(t, env, "First")
	if p1.Code != "TG_001" {
		t.Errorf("first code = %s, want TG_001", p1.Code)
	}
	if p1.Status != models.StatusNeedsLogin {
		t.Errorf("status = %s, want needs_login", p1.Status)
	}
	if p1.ProviderType != models.ProviderDesktopWorkdir {
		t.Errorf("provider = %s", p1.ProviderType)
	}
	if _, err := os.Stat(p1.ProfilePath); err != nil {
		t.Error("profile folder must be created")
	}
	// Phone must be stored masked: +1 555 123 4567 → first 2 and last 2 digits visible.
	if strings.Count(p1.PhoneMask, "*") == 0 || strings.Contains(p1.PhoneMask, "123") {
		t.Errorf("phone must be masked, got %q", p1.PhoneMask)
	}

	p2 := mustCreateProfile(t, env, "Second")
	if p2.Code != "TG_002" {
		t.Errorf("second code = %s, want TG_002", p2.Code)
	}

	// Title required.
	if _, err := env.Profile.CreateProfileByPhoneDraft(CreateProfileByPhoneInput{}); err == nil {
		t.Error("empty title must be rejected")
	}
}

func TestMaskPhone(t *testing.T) {
	for in, want := range map[string]string{
		"":              "",
		"+79991234567":  "+79*******67",
		"+1 555 000 11": "+1 5** *** 11",
		"12345":         "12345", // too short to mask meaningfully
	} {
		if got := maskPhone(in); got != want {
			t.Errorf("maskPhone(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSearchAndTagsAndProxyAssign(t *testing.T) {
	env := newTestEnv(t)
	p1 := mustCreateProfile(t, env, "Alpha work")
	p2 := mustCreateProfile(t, env, "Beta personal")

	if err := env.Profile.AssignTags([]int64{p1.ID}, []string{"Work", "Main"}); err != nil {
		t.Fatal(err)
	}

	found, err := env.Profile.SearchProfiles("alpha", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].ID != p1.ID {
		t.Errorf("search by title failed: %+v", found)
	}

	found, err = env.Profile.SearchProfiles("", "work", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 || found[0].ID != p1.ID {
		t.Error("tag filter must be case-insensitive")
	}

	// Proxy assignment.
	px, err := env.Proxy.CreateProxy(ProxyInputFixture())
	if err != nil {
		t.Fatal(err)
	}
	if err := env.Profile.AssignProxy([]int64{p1.ID, p2.ID}, &px.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := env.Profile.GetProfile(p2.ID)
	if got.ProxyID == nil || *got.ProxyID != px.ID || got.ProxyName == "" {
		t.Errorf("proxy not assigned: %+v", got.ProxyID)
	}
	// Unassign.
	if err := env.Profile.AssignProxy([]int64{p1.ID}, nil); err != nil {
		t.Fatal(err)
	}
	got, _ = env.Profile.GetProfile(p1.ID)
	if got.ProxyID != nil {
		t.Error("proxy must be cleared")
	}
	// Assigning a nonexistent proxy fails.
	bad := int64(9999)
	if err := env.Profile.AssignProxy([]int64{p1.ID}, &bad); err == nil {
		t.Error("nonexistent proxy must be rejected")
	}
}

func TestArchiveAndDeleteRefusedWhileRunning(t *testing.T) {
	env := newTestEnv(t)
	p := mustCreateProfile(t, env, "Busy")

	env.Launch.mu.Lock()
	env.Launch.running[p.ID] = &runningProfile{PID: os.Getpid(), StartedAt: time.Now()}
	env.Launch.mu.Unlock()

	if err := env.Profile.ArchiveProfile(p.ID); err == nil {
		t.Error("archive while running must be refused")
	}
	if err := env.Profile.DeleteProfileMetadataOnly(p.ID); err == nil {
		t.Error("delete while running must be refused")
	}

	env.Launch.MarkProfileClosed(p.ID)
	if err := env.Profile.ArchiveProfile(p.ID); err != nil {
		t.Errorf("archive after close failed: %v", err)
	}

	// Delete removes the row but keeps files.
	if err := env.Profile.DeleteProfileMetadataOnly(p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := env.Profile.GetProfile(p.ID); err == nil {
		t.Error("profile row must be gone")
	}
	if _, err := os.Stat(p.ProfilePath); err != nil {
		t.Error("files must be left on disk")
	}
}
