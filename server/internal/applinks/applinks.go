package applinks

import (
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
)

const (
	InvitePrefix         = "/r/"
	AssetLinksPath       = "/.well-known/assetlinks.json"
	AppleAssociationPath = "/.well-known/apple-app-site-association"
	cacheControl         = "public, max-age=3600"
)

var (
	androidPackagePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)+$`)
	certDigestPattern     = regexp.MustCompile(`^([0-9A-F]{2}:){31}[0-9A-F]{2}$`)
	appleTeamIDPattern    = regexp.MustCompile(`^[A-Z0-9]{10}$`)
	appleBundleIDPattern  = regexp.MustCompile(`^[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+$`)
)

type Config struct {
	AndroidPackage     string
	AndroidCertDigests []string
	AppleTeamID        string
	AppleBundleID      string
}

func (c Config) Android() bool { return c.AndroidPackage != "" }

func (c Config) Apple() bool { return c.AppleTeamID != "" }

func (c Config) Validate() error {
	var errs []error
	if c.Android() != (len(c.AndroidCertDigests) > 0) {
		errs = append(errs, errors.New("the Android package and its certificate digests are set together or not at all"))
	}
	if c.Android() && !androidPackagePattern.MatchString(c.AndroidPackage) {
		errs = append(errs, errors.New("the Android package is not a dotted application id"))
	}
	for _, digest := range c.AndroidCertDigests {
		if !certDigestPattern.MatchString(strings.ToUpper(digest)) {
			errs = append(errs, errors.New("a certificate digest is not 32 colon separated hex bytes"))
			break
		}
	}
	if c.Apple() != (c.AppleBundleID != "") {
		errs = append(errs, errors.New("the Apple team id and bundle id are set together or not at all"))
	}
	if c.Apple() && !appleTeamIDPattern.MatchString(c.AppleTeamID) {
		errs = append(errs, errors.New("the Apple team id is not 10 uppercase letters or digits"))
	}
	if c.AppleBundleID != "" && !appleBundleIDPattern.MatchString(c.AppleBundleID) {
		errs = append(errs, errors.New("the Apple bundle id is not a dotted bundle id"))
	}
	return errors.Join(errs...)
}

type Mux interface {
	Handle(pattern string, handler http.Handler)
}

func Register(mux Mux, config Config) {
	if config.Android() {
		mux.Handle("GET "+AssetLinksPath, document(assetLinks(config)))
	}
	if config.Apple() {
		mux.Handle("GET "+AppleAssociationPath, document(appleAssociation(config)))
	}
}

func document(body []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", cacheControl)
		_, _ = w.Write(body)
	})
}

type assetStatement struct {
	Relation []string    `json:"relation"`
	Target   assetTarget `json:"target"`
}

type assetTarget struct {
	Namespace    string   `json:"namespace"`
	PackageName  string   `json:"package_name"`
	Fingerprints []string `json:"sha256_cert_fingerprints"`
}

func assetLinks(config Config) []byte {
	fingerprints := make([]string, len(config.AndroidCertDigests))
	for i, digest := range config.AndroidCertDigests {
		fingerprints[i] = strings.ToUpper(digest)
	}
	return mustMarshal([]assetStatement{{
		Relation: []string{"delegate_permission/common.handle_all_urls"},
		Target:   assetTarget{Namespace: "android_app", PackageName: config.AndroidPackage, Fingerprints: fingerprints},
	}})
}

type appleSite struct {
	AppLinks appleAppLinks `json:"applinks"`
}

type appleAppLinks struct {
	Details []appleDetail `json:"details"`
}

type appleDetail struct {
	AppIDs     []string            `json:"appIDs"`
	Components []map[string]string `json:"components"`
}

func appleAssociation(config Config) []byte {
	return mustMarshal(appleSite{AppLinks: appleAppLinks{Details: []appleDetail{{
		AppIDs:     []string{config.AppleTeamID + "." + config.AppleBundleID},
		Components: []map[string]string{{"/": InvitePrefix + "*"}},
	}}}})
}

func mustMarshal(value any) []byte {
	body, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return body
}
