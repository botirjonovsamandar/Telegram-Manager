package services

import (
	"strings"
	"testing"

	"tgmanager/internal/models"
)

func TestBuildTelegramLaunchCommand(t *testing.T) {
	argv, display, err := BuildTelegramLaunchCommand(
		`C:\Program Files\Telegram Desktop\Telegram.exe`,
		`C:\Data\My Profiles\TG_001`,
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(argv) != 2 || argv[0] != "-workdir" {
		t.Errorf("argv = %v, want [-workdir <path>]", argv)
	}
	if strings.Contains(argv[1], `"`) {
		t.Error("argv path must not be pre-quoted (exec.Command quotes it)")
	}
	// Display string is for humans and must quote both paths (spaces!).
	if !strings.Contains(display, `"C:\Program Files\Telegram Desktop\Telegram.exe"`) ||
		!strings.Contains(display, `-workdir "C:\Data\My Profiles\TG_001"`) {
		t.Errorf("display = %q", display)
	}
}

func TestBuildTelegramLaunchCommandErrors(t *testing.T) {
	if _, _, err := BuildTelegramLaunchCommand("", `C:\x`); err == nil {
		t.Error("missing exe path must fail")
	}
	if _, _, err := BuildTelegramLaunchCommand(`C:\t.exe`, ""); err == nil {
		t.Error("missing workdir must fail")
	}
}

func TestValidateLaunchability(t *testing.T) {
	env := newTestEnv(t)
	p := mustCreateProfile(t, env, "Acc")

	// Fresh phone-draft profile: folder exists, no tdata yet.
	if got := env.Launch.ValidateLaunchability(p, false); got != models.LaunchabilityNeedsLogin {
		t.Errorf("fresh profile launchability = %s, want needs_login", got)
	}

	// Session-file provider is never launchable via Telegram Desktop.
	p2 := p
	p2.ProviderType = models.ProviderSessionFile
	if got := env.Launch.ValidateLaunchability(p2, false); got != models.LaunchabilityNotSupported {
		t.Errorf("session file launchability = %s, want not_supported", got)
	}

	// Broken path.
	p3 := p
	p3.ProfilePath = `C:\definitely\not\here\TG_xxx`
	if got := env.Launch.ValidateLaunchability(p3, false); got != models.LaunchabilityBrokenPath {
		t.Errorf("broken path launchability = %s, want broken_path", got)
	}

	// Assigned proxy that no longer exists.
	if got := env.Launch.ValidateLaunchability(p, true); got != models.LaunchabilityProxyMissing {
		t.Errorf("missing proxy launchability = %s, want proxy_missing", got)
	}
}

func TestLaunchRefusesSessionFileAndMissingExe(t *testing.T) {
	env := newTestEnv(t)
	p := mustCreateProfile(t, env, "Acc")

	// No Telegram.exe configured → clear error, recorded as failed launch.
	if _, err := env.Launch.LaunchProfile(p.ID, false); err == nil ||
		!strings.Contains(err.Error(), "Telegram.exe") {
		t.Errorf("expected Telegram.exe error, got %v", err)
	}
	hist, err := env.Launch.ListLaunchHistory(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 1 || hist[0].Result != models.LaunchResultFailed {
		t.Errorf("launch failure must be recorded in history, got %+v", hist)
	}
}
