package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	androidHost "github.com/egoist/mygo/internal/mobile/android"
)

// fakeADB has adb run commands on this computer as a device of that API level with
// the user in front would, its app's data in the folder it returns, and log them
// to the file.
func fakeADB(t *testing.T, user, sdkVersion string) (data, log string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("a shell script")
	}
	sdk := t.TempDir()
	data, log = filepath.Join(sdk, "data"), filepath.Join(sdk, "log")
	for _, dir := range []string{filepath.Join(sdk, "platforms"), filepath.Join(sdk, "platform-tools"), data} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	runAs := "run-as com.example.app"
	if user != "0" {
		runAs += " --user " + user
	}
	script := `#!/bin/sh
shift 2 # -s serial
echo "$*" >> "` + log + `"
case "$*" in
"shell am get-current-user") echo ` + user + ` ;;
"shell getprop ro.build.version.sdk") echo ` + sdkVersion + ` ;;
"shell ` + runAs + ` sh -c "*)
	[ -z "$ADB_FAILS" ] || exit 1
	cd "` + data + `" && eval "${2#` + runAs + ` }" ;;
esac
`
	if err := os.WriteFile(filepath.Join(sdk, "platform-tools", "adb"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("ANDROID_HOME", sdk)
	t.Setenv("ANDROID_SDK_ROOT", sdk)
	return data, log
}

func launchWithEnv(env ...string) error {
	s := &devSession{device: &mobileDevice{platform: "android", id: "serial"}}
	_, _, err := s.launchAndroid(&Config{Identifier: "com.example.app"}, "app", env)
	return err
}

// Each start names a file of its own, whose name nothing else can know.
func TestAndroidEnvironmentIsForOneStart(t *testing.T) {
	data, log := fakeADB(t, "0", "26")
	dir := filepath.Join(data, "no_backup", "mygo-env")
	start := regexp.MustCompile(`shell am start .* --es mygo\.env ([0-9a-f]{32})\n`)
	last := ""
	for range 2 {
		if err := launchWithEnv("MYGO_DEV=1", "QUOTES='a' \"b\" $c"); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(log)
		all := start.FindAllStringSubmatch(string(b), -1)
		if len(all) == 0 {
			t.Fatalf("no start with a name:\n%s", b)
		}
		name := all[len(all)-1][1]
		if name == last {
			t.Errorf("%s names two starts", name)
		}
		last = name
		files, err := os.ReadDir(dir)
		if err != nil || len(files) != 1 || files[0].Name() != name {
			t.Fatalf("files %v, %v, not %s alone", files, err, name)
		}
		if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != "MYGO_DEV=1\nQUOTES='a' \"b\" $c" {
			t.Errorf("%q, %v", b, err)
		}
	}
}

// An environment that didn't arrive starts nothing.
func TestAndroidEnvironmentThatFails(t *testing.T) {
	_, log := fakeADB(t, "0", "26")
	t.Setenv("ADB_FAILS", "1")
	if err := launchWithEnv("MYGO_DEV=1"); err == nil || !strings.Contains(err.Error(), "run-as") {
		t.Errorf("%v", err)
	}
	if b, _ := os.ReadFile(log); strings.Contains(string(b), "am start") {
		t.Errorf("started:\n%s", b)
	}
}

// All that touches the app is about the user in front. run-as is told of one but
// the first, whom it can't take before Android 10.
func TestAndroidLaunchIsOfOneUser(t *testing.T) {
	for _, c := range []struct{ user, sdk string }{{"0", "26"}, {"0", "36"}, {"10", "29"}, {"10", "36"}} {
		t.Run(c.user+" on "+c.sdk, func(t *testing.T) {
			_, log := fakeADB(t, c.user, c.sdk)
			if err := launchWithEnv("MYGO_DEV=1"); err != nil {
				t.Fatal(err)
			}
			b, _ := os.ReadFile(log)
			seen := 0
			for line := range strings.Lines(string(b)) {
				if !strings.Contains(line, "com.example.app") {
					continue
				}
				seen++
				want := c.user != "0" || !strings.Contains(line, "run-as")
				if strings.Contains(line, "--user "+c.user+" ") != want {
					t.Errorf("names the user: %v, for %s", !want, line)
				}
			}
			if seen < 4 { // Stop, clean up, write and start.
				t.Errorf("%d commands:\n%s", seen, b)
			}
		})
	}
	_, log := fakeADB(t, "10", "28")
	if err := launchWithEnv("MYGO_DEV=1"); err == nil || !strings.Contains(err.Error(), "Android 10") {
		t.Errorf("another user on Android 9: %v", err)
	}
	if b, _ := os.ReadFile(log); strings.Contains(string(b), "com.example.app") {
		t.Errorf("touched the app:\n%s", b)
	}
}

// What a launch writes has its own name from the start, so that another at the
// same moment can't mix with it.
func TestAndroidEnvironmentIsWrittenUnderItsName(t *testing.T) {
	_, log := fakeADB(t, "0", "36")
	if err := launchWithEnv("MYGO_DEV=1"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(log)
	name := regexp.MustCompile(`mygo\.env ([0-9a-f]{32})\n`).FindStringSubmatch(string(b))
	if name == nil || !strings.Contains(string(b), "cat > no_backup/mygo-env/"+name[1]+".new ") {
		t.Errorf("name %q:\n%s", name, b)
	}
}

// A line break would make another variable of the rest.
func TestAndroidEnvironmentRefusesLineBreaks(t *testing.T) {
	_, log := fakeADB(t, "0", "26")
	for _, br := range []string{"\n", "\r"} {
		err := launchWithEnv("MYGO_DEV=1", "FIRST=secret"+br+"SECOND=third")
		if err == nil || !strings.Contains(err.Error(), "FIRST") || strings.Contains(err.Error(), "secret") {
			t.Errorf("%q: %v", br, err)
		}
	}
	if b, _ := os.ReadFile(log); strings.Contains(string(b), "am start") {
		t.Errorf("started:\n%s", b)
	}
}

// The host reads what adb wrote, outside of what backups hold, and takes no more
// than a name from the Intent, which may come from any app.
func TestAndroidHostEnvironment(t *testing.T) {
	read := func(name string) string {
		b, err := fs.ReadFile(androidHost.Files, "mygo/src/main/java/dev/mygo/"+name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	kt := read("Go.kt")
	for _, s := range []string{`Regex("[0-9a-f]{32}")`, "NAME.matches(name)", `File(c.noBackupFilesDir, "mygo-env")`, "dir.deleteRecursively()"} {
		if !strings.Contains(kt, s) {
			t.Errorf("Go.kt has no %s", s)
		}
	}
	if n := strings.Count(read("HostImpl.kt"), `"mygo.env"`); n != 1 || !strings.Contains(read("HostImpl.kt"), `DevEnvironment.take(a, intent?.getStringExtra("mygo.env"))`) {
		t.Errorf("HostImpl.kt uses mygo.env %d times", n)
	}
}
