package domain

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/samber/lo"
	"github.com/samber/oops"
	"golang.org/x/net/idna"

	"github.com/traPtitech/neoshowcase/pkg/util/ds"
)

var domainRegexp = regexp.MustCompile(`^[a-z0-9-_]+(\.[a-z0-9-_]+)*$`)

func ValidateDomain(domain string) error {
	// ドメインが大文字を含むときはエラー
	if domain != strings.ToLower(domain) {
		return oops.Errorf("domain %v must be lower case", domain)
	}

	// 半角数字と英小文字以外を含むときはエラー
	if !domainRegexp.MatchString(domain) {
		return oops.Errorf("domain %v must consist of lower alpha-numeric letters, hyphen (-), or underscore (_)", domain)
	}

	// 面倒なのでtrailing dotは無しで統一
	if strings.HasSuffix(domain, ".") {
		return oops.Errorf("trailing dot not allowed in domain %v", domain)
	}
	if strings.HasPrefix(domain, ".") {
		return oops.Errorf("leading dot not allowed in domain %v", domain)
	}
	// allow underscore; Showcaseとのcompatibilityのため 本来はホスト名にunderscoreが入るのはダメ
	// https://stackoverflow.com/questions/2180465/can-domain-name-subdomains-have-an-underscore-in-it
	_, err := idna.Lookup.ToUnicode(strings.ReplaceAll(domain, "_", "-"))
	if err != nil {
		return oops.Wrapf(err, "invalid domain %v", domain)
	}
	return nil
}

func ValidateWildcardDomain(domain string) error {
	if !strings.HasPrefix(domain, "*.") {
		return oops.Errorf("wildcard domain needs to begin with *. (got %v)", domain)
	}
	baseDomain := strings.TrimPrefix(domain, "*.")
	return ValidateDomain(baseDomain)
}

func ValidatePossibleWildcardDomain(domain string) error {
	err := ValidateWildcardDomain(domain)
	if err == nil {
		return nil
	}
	return ValidateDomain(domain)
}

func ContainsDomain(source, target string) bool {
	if source == target {
		return true
	}
	if strings.HasPrefix(source, "*.") {
		baseSource := strings.TrimPrefix(source, "*")
		if strings.HasSuffix(target, baseSource) {
			return true
		}
	}
	return false
}

type AvailableDomain struct {
	Domain         string
	ExcludeDomains []string
	AuthAvailable  bool
	AlreadyBound   bool // Actual availability (whether domain is bound to a specific app or not)
}

type AvailableDomainSlice []*AvailableDomain

func (a *AvailableDomain) Validate() error {
	if err := ValidatePossibleWildcardDomain(a.Domain); err != nil {
		return err
	}
	for _, excludeDomain := range a.ExcludeDomains {
		if err := ValidatePossibleWildcardDomain(excludeDomain); err != nil {
			return err
		}
		if !ContainsDomain(a.Domain, excludeDomain) {
			return oops.Errorf("exclude domain %v is not contained within %v", excludeDomain, a.Domain)
		}
	}
	return nil
}

func (a *AvailableDomain) IsAlreadyBound(existing []*Application) bool {
	if strings.HasPrefix(a.Domain, "*.") {
		// Wildcard domain cannot be bound to one app, it has infinite number of subdomains
		return false
	} else {
		return lo.ContainsBy(existing, func(app *Application) bool {
			return lo.ContainsBy(app.Websites, func(w *Website) bool {
				return w.FQDN == a.Domain && w.PathPrefix == "/" // Intentional vague checking of http or https
			})
		})
	}
}

func (a *AvailableDomain) Match(fqdn string) bool {
	for _, excludeDomain := range a.ExcludeDomains {
		if ContainsDomain(excludeDomain, fqdn) {
			return false
		}
	}
	return ContainsDomain(a.Domain, fqdn)
}

func (s AvailableDomainSlice) IsAvailable(fqdn string) bool {
	return lo.ContainsBy(s, func(ad *AvailableDomain) bool {
		return ad.Match(fqdn)
	})
}

func (s AvailableDomainSlice) IsAuthAvailable(fqdn string) bool {
	return lo.ContainsBy(s, func(ad *AvailableDomain) bool {
		return ad.Match(fqdn) && ad.AuthAvailable
	})
}

type AuthenticationType int

const (
	AuthenticationTypeOff AuthenticationType = iota
	AuthenticationTypeSoft
	AuthenticationTypeHard
)

type Website struct {
	ID             string
	FQDN           string
	PathPrefix     string
	StripPrefix    bool
	HTTPS          bool
	H2C            bool
	HTTPPort       int
	Authentication AuthenticationType
}

func (w *Website) Compare(other *Website) bool {
	return strings.Compare(w.ID, other.ID) < 0
}

func (w *Website) Validate() error {
	if err := ValidateDomain(w.FQDN); err != nil {
		return oops.Wrapf(err, "invalid domain")
	}
	if !strings.HasPrefix(w.PathPrefix, "/") {
		return oops.New("path_prefix has to start with /")
	}
	if w.PathPrefix != "/" && strings.HasSuffix(w.PathPrefix, "/") {
		return oops.New("path_prefix requires no trailing slash")
	}
	if w.StripPrefix && w.PathPrefix == "/" {
		return oops.New("strip_prefix has to be false when path_prefix is /")
	}
	u, err := url.ParseRequestURI(w.PathPrefix)
	if err != nil {
		return oops.Wrapf(err, "invalid path")
	}
	if u.EscapedPath() != w.PathPrefix {
		return oops.New("invalid path: either not escaped or contains non-path elements")
	}
	if err = isValidPort(w.HTTPPort); err != nil {
		return oops.Wrapf(err, "invalid http port")
	}
	return nil
}

func (w *Website) Normalize() {
	w.FQDN = strings.ToLower(w.FQDN)
}

func (w *Website) pathComponents() []string {
	// NOTE: empty PathPrefix must not exist
	if w.PathPrefix == "/" {
		return []string{}
	}
	return strings.Split(w.PathPrefix[1:], "/")
}

func (w *Website) pathContainedBy(target *Website) bool {
	this := w.pathComponents()
	other := target.pathComponents()
	return ds.HasPrefix(this, other)
}

func (w *Website) Equals(target *Website) bool {
	if w.FQDN != target.FQDN {
		return false
	}
	if w.HTTPS != target.HTTPS {
		return false
	}
	return w.PathPrefix == target.PathPrefix
}

func (w *Website) overlapsWith(target *Website) bool {
	if w.FQDN != target.FQDN {
		return false
	}
	if w.HTTPS != target.HTTPS {
		return false
	}
	return w.pathContainedBy(target) || target.pathContainedBy(w)
}

// WebsiteConflicts reports whether any website of a is the same as another website,
// or is nested with a website of another application that is not in the same group as a.
// Websites of a may nest with each other, but a standalone application is in no group,
// so its websites cannot nest with those of any other application.
func (a *Application) WebsiteConflicts(existing []*Application) bool {
	for _, w := range a.Websites {
		// check with all other websites
		for _, other := range append(existing, a) {
			for _, w2 := range other.Websites {
				if a.ID == other.ID && w.ID == w2.ID {
					continue
				}
				if w.Equals(w2) {
					return true
				}
				if a.ID != other.ID && w.overlapsWith(w2) && !a.inSameGroupAs(other) {
					return true
				}
			}
		}
	}
	return false
}

func (a *Application) inSameGroupAs(other *Application) bool {
	return a.GroupID.Valid && a.GroupID == other.GroupID
}

// GroupByNestedWebsites splits apps into sets of applications whose websites are the same or nested,
// directly or through other applications in the same set. Websites of the same application are not compared.
// Every application appears in exactly one set, and sets and their applications keep the order of apps.
func GroupByNestedWebsites(apps []*Application) [][]*Application {
	parent := make([]int, len(apps))
	for i := range parent {
		parent[i] = i
	}
	var find func(i int) int
	find = func(i int) int {
		if parent[i] != i {
			parent[i] = find(parent[i])
		}
		return parent[i]
	}
	for i := range apps {
		for j := i + 1; j < len(apps); j++ {
			if websitesOverlap(apps[i], apps[j]) {
				parent[find(j)] = find(i)
			}
		}
	}

	var sets [][]*Application
	setIndex := make(map[int]int)
	for i, app := range apps {
		root := find(i)
		idx, ok := setIndex[root]
		if !ok {
			idx = len(sets)
			setIndex[root] = idx
			sets = append(sets, nil)
		}
		sets[idx] = append(sets[idx], app)
	}
	return sets
}

func websitesOverlap(a, b *Application) bool {
	return lo.SomeBy(a.Websites, func(w *Website) bool {
		return lo.SomeBy(b.Websites, func(w2 *Website) bool { return w.overlapsWith(w2) })
	})
}
