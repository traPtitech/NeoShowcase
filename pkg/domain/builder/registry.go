package builder

import (
	"context"
	"strings"

	"github.com/traPtitech/neoshowcase/pkg/domain/image"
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

func (c *ImageConfig) ImageRepository(appID string) image.Repository {
	return image.Repository{Registry: c.Registry.Addr, Path: c.NamePrefix + appID}
}

func (c *ImageConfig) TmpImageRepository(appID string) image.Repository {
	return image.Repository{Registry: c.Registry.Addr, Path: c.TmpNamePrefix + appID}
}

func (c *ImageConfig) ImageName(appID string) string {
	return c.ImageRepository(appID).String()
}

func (c *ImageConfig) TmpImageName(appID string) string {
	return c.TmpImageRepository(appID).String()
}

// AppRepositories returns the repositories of ImageName and TmpImageName of the app, without the registry address.
func (c *ImageConfig) AppRepositories(appID string) []string {
	return []string{c.ImageRepository(appID).Path, c.TmpImageRepository(appID).Path}
}

// IsAppRepository reports whether the repository (without the registry address) is under NamePrefix or TmpNamePrefix,
// where the images of any app are placed.
func (c *ImageConfig) IsAppRepository(repo string) bool {
	return strings.HasPrefix(repo, c.NamePrefix) || strings.HasPrefix(repo, c.TmpNamePrefix)
}
