package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// makeFakeTData creates a folder that structurally looks like a Telegram
// Desktop workdir: <dir>/tdata/{key_datas, D877F783D5D3EF8C/}.
// Only names matter — contents are never read by the app.
func makeFakeTData(t *testing.T, withAccountDir bool) (workdir, tdata string) {
	t.Helper()
	workdir = t.TempDir()
	tdata = filepath.Join(workdir, "tdata")
	if err := os.MkdirAll(tdata, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tdata, "key_datas"), []byte("fake"), 0o600); err != nil {
		t.Fatal(err)
	}
	if withAccountDir {
		if err := os.MkdirAll(filepath.Join(tdata, "D877F783D5D3EF8C"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return workdir, tdata
}

func TestValidateTDataPath(t *testing.T) {
	env := newTestEnv(t)
	workdir, tdata := makeFakeTData(t, true)

	// Selecting the workdir.
	v := env.TData.ValidateTDataPath(workdir)
	if !v.Valid {
		t.Fatalf("workdir must validate, got reason %q", v.Reason)
	}
	if v.TDataPath != tdata || v.Workdir != workdir {
		t.Errorf("normalization wrong: workdir=%q tdata=%q", v.Workdir, v.TDataPath)
	}
	if !v.LoggedIn {
		t.Error("account dir present → loggedIn heuristic must be true")
	}

	// Selecting the tdata folder itself.
	v2 := env.TData.ValidateTDataPath(tdata)
	if !v2.Valid || v2.TDataPath != tdata || v2.Workdir != workdir {
		t.Errorf("tdata-direct selection wrong: %+v", v2)
	}

	// A random folder must be rejected.
	junk := t.TempDir()
	os.WriteFile(filepath.Join(junk, "readme.txt"), []byte("x"), 0o600)
	if v3 := env.TData.ValidateTDataPath(junk); v3.Valid {
		t.Error("random folder must not validate as tdata")
	}

	// Nonexistent path.
	if v4 := env.TData.ValidateTDataPath(filepath.Join(junk, "nope")); v4.Valid {
		t.Error("missing folder must not validate")
	}
}

func TestPreventOverlappingPaths(t *testing.T) {
	env := newTestEnv(t)
	p := mustCreateProfile(t, env, "First")

	// Same path, nested inside, and parent must all be rejected.
	for _, cand := range []string{
		p.ProfilePath,
		filepath.Join(p.ProfilePath, "tdata"),
		filepath.Dir(p.ProfilePath),
	} {
		if err := env.TData.PreventOverlappingPaths(cand, 0); err == nil {
			t.Errorf("candidate %q overlaps profile %s but was accepted", cand, p.Code)
		} else if !strings.Contains(err.Error(), p.Code) {
			t.Errorf("error should mention the conflicting profile: %v", err)
		}
	}

	// Unrelated path is fine.
	if err := env.TData.PreventOverlappingPaths(t.TempDir(), 0); err != nil {
		t.Errorf("unrelated path rejected: %v", err)
	}

	// The profile's own path is fine when excluded (e.g. editing itself).
	if err := env.TData.PreventOverlappingPaths(p.ProfilePath, p.ID); err != nil {
		t.Errorf("self-exclusion failed: %v", err)
	}
}

func TestImportTDataLinkCopyMove(t *testing.T) {
	env := newTestEnv(t)

	// link mode keeps the external path.
	wd1, td1 := makeFakeTData(t, true)
	p1, err := env.Profile.ImportTDataProfile(ImportTDataInput{SourcePath: wd1, Title: "Linked", Mode: "link"})
	if err != nil {
		t.Fatal(err)
	}
	if p1.ProviderType != "external_tdata" || p1.TDataPath != td1 {
		t.Errorf("link import wrong: provider=%s tdata=%s", p1.ProviderType, p1.TDataPath)
	}

	// copy mode copies into managed storage, source stays.
	wd2, _ := makeFakeTData(t, true)
	p2, err := env.Profile.ImportTDataProfile(ImportTDataInput{SourcePath: wd2, Title: "Copied", Mode: "copy"})
	if err != nil {
		t.Fatal(err)
	}
	if p2.ProviderType != "imported_tdata" {
		t.Errorf("copy import provider = %s", p2.ProviderType)
	}
	if !strings.HasPrefix(strings.ToLower(p2.ProfilePath), strings.ToLower(env.ProfilesRoot)) {
		t.Errorf("copied profile must live under profiles root: %s", p2.ProfilePath)
	}
	if _, err := os.Stat(filepath.Join(p2.TDataPath, "key_datas")); err != nil {
		t.Error("copied tdata missing files")
	}
	if _, err := os.Stat(filepath.Join(wd2, "tdata", "key_datas")); err != nil {
		t.Error("copy mode must leave the source in place")
	}

	// move mode makes a safety backup first, then moves.
	wd3, _ := makeFakeTData(t, true)
	p3, err := env.Profile.ImportTDataProfile(ImportTDataInput{SourcePath: wd3, Title: "Moved", Mode: "move"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(p3.TDataPath, "key_datas")); err != nil {
		t.Error("moved tdata missing files")
	}
	if _, err := os.Stat(filepath.Join(wd3, "tdata")); !os.IsNotExist(err) {
		t.Error("move mode must remove the source tdata")
	}
	// Safety backup file must exist in the backups root.
	entries, err := os.ReadDir(env.BackupsRoot)
	if err != nil {
		t.Fatal(err)
	}
	foundZip := false
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".zip") {
			foundZip = true
		}
	}
	if !foundZip {
		t.Error("move mode must create a pre-move safety backup zip")
	}

	// importing an overlapping source again must be rejected.
	if _, err := env.Profile.ImportTDataProfile(ImportTDataInput{SourcePath: wd1, Title: "Dup", Mode: "link"}); err == nil {
		t.Error("importing the same external folder twice must be rejected")
	}
}
