package builder

import (
	"context"
	"strings"
)

type RegistryConfig struct {
	Scheme   string `mapstructure:"scheme" yaml:"scheme"`
	Addr     string `mapstructure:"addr" yaml:"addr"`
	Username string `mapstructure:"username" yaml:"username"`
	Password string `mapstructure:"password" yaml:"password"`
}

type ImageConfig struct {
	Registry      RegistryConfig `mapstructure:"registry" yaml:"registry"`
	NamePrefix    string         `mapstructure:"namePrefix" yaml:"namePrefix"`
	TmpNamePrefix string         `mapstructure:"tmpNamePrefix" yaml:"tmpNamePrefix"`
}

type RegistryClient interface {
	DeleteImage(ctx context.Context, image, tag string) error
	GetTags(ctx context.Context, image string) ([]string, error)
	GetImageSize(ctx context.Context, image, tag string) (int64, error)
}

func (c *ImageConfig) ImageName(appID string) string {
	return c.Registry.Addr + "/" + c.repository(appID)
}

func (c *ImageConfig) TmpImageName(appID string) string {
	return c.Registry.Addr + "/" + c.tmpRepository(appID)
}

// AppRepositories returns the repositories of ImageName and TmpImageName of the app, without the registry address.
func (c *ImageConfig) AppRepositories(appID string) []string {
	return []string{c.repository(appID), c.tmpRepository(appID)}
}

// IsAppRepository reports whether the repository (without the registry address) is under NamePrefix or TmpNamePrefix,
// where the images of any app are placed.
func (c *ImageConfig) IsAppRepository(repo string) bool {
	return strings.HasPrefix(repo, c.NamePrefix) || strings.HasPrefix(repo, c.TmpNamePrefix)
}

func (c *ImageConfig) repository(appID string) string {
	return c.NamePrefix + appID
}

func (c *ImageConfig) tmpRepository(appID string) string {
	return c.TmpNamePrefix + appID
}
