package applinks

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const (
	digest      = "14:6D:E9:83:C5:73:06:50:D8:EE:B9:95:2F:34:FC:64:16:A0:83:42:E6:1D:BE:A8:8A:04:96:B2:3F:CF:44:E5"
	otherDigest = "AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99:AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99"
)

func configured() Config {
	return Config{
		AndroidPackage:     "com.example.hypedomino",
		AndroidCertDigests: []string{strings.ToLower(digest), otherDigest},
		AppleTeamID:        "ABCDE12345",
		AppleBundleID:      "com.example.hypedomino",
	}
}

func get(t *testing.T, config Config, path string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	Register(mux, config)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder
}

func TestAssetLinksNameThePackageAndEveryDigestInUppercase(t *testing.T) {
	response := get(t, configured(), AssetLinksPath)

	want := `[{"relation":["delegate_permission/common.handle_all_urls"],"target":{"namespace":"android_app","package_name":"com.example.hypedomino","sha256_cert_fingerprints":["` + digest + `","` + otherDigest + `"]}}]`
	if response.Code != http.StatusOK || response.Body.String() != want {
		t.Fatalf("status %d body %s", response.Code, response.Body)
	}
	if response.Header().Get("Content-Type") != "application/json" || response.Header().Get("Cache-Control") != cacheControl {
		t.Fatalf("headers %v", response.Header())
	}
}

func TestTheAppleAssociationOpensOnlyInviteLinksInTheApp(t *testing.T) {
	response := get(t, configured(), AppleAssociationPath)

	want := `{"applinks":{"details":[{"appIDs":["ABCDE12345.com.example.hypedomino"],"components":[{"/":"/r/*"}]}]}}`
	if response.Code != http.StatusOK || response.Body.String() != want {
		t.Fatalf("status %d body %s", response.Code, response.Body)
	}
	if response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("headers %v", response.Header())
	}
}

func TestAnUnconfiguredPlatformIsNotFound(t *testing.T) {
	for _, path := range []string{AssetLinksPath, AppleAssociationPath} {
		if response := get(t, Config{}, path); response.Code != http.StatusNotFound {
			t.Fatalf("%s status %d", path, response.Code)
		}
	}
	android := Config{AndroidPackage: "com.example.hypedomino", AndroidCertDigests: []string{digest}}
	if response := get(t, android, AppleAssociationPath); response.Code != http.StatusNotFound {
		t.Fatalf("apple status %d", response.Code)
	}
	if response := get(t, android, AssetLinksPath); response.Code != http.StatusOK {
		t.Fatalf("android status %d", response.Code)
	}
}

func TestOnlyGetIsAnswered(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux, configured())
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, AssetLinksPath, nil))
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d", recorder.Code)
	}
}

func TestValidateAcceptsNothingOrCompletePlatforms(t *testing.T) {
	if err := (Config{}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := configured().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRefusesIncompleteOrMalformedValues(t *testing.T) {
	cases := map[string]func(*Config){
		"package without digests":  func(c *Config) { c.AndroidCertDigests = nil },
		"digests without package":  func(c *Config) { c.AndroidPackage = "" },
		"package without dot":      func(c *Config) { c.AndroidPackage = "hypedomino" },
		"package with dash":        func(c *Config) { c.AndroidPackage = "com.example.hype-domino" },
		"short digest":             func(c *Config) { c.AndroidCertDigests = []string{digest[3:]} },
		"digest without colons":    func(c *Config) { c.AndroidCertDigests = []string{strings.ReplaceAll(digest, ":", "")} },
		"digest with a bad byte":   func(c *Config) { c.AndroidCertDigests = []string{"ZZ" + digest[2:]} },
		"team without bundle":      func(c *Config) { c.AppleBundleID = "" },
		"bundle without team":      func(c *Config) { c.AppleTeamID = "" },
		"lowercase team":           func(c *Config) { c.AppleTeamID = "abcde12345" },
		"short team":               func(c *Config) { c.AppleTeamID = "ABCDE1234" },
		"bundle without dot":       func(c *Config) { c.AppleBundleID = "hypedomino" },
		"bundle with a bad symbol": func(c *Config) { c.AppleBundleID = "com.example/hypedomino" },
	}
	for name, change := range cases {
		config := configured()
		change(&config)
		if err := config.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
