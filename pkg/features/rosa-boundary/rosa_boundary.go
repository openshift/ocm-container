package rosaboundary

import (
	"fmt"
	"os"
	"slices"

	"github.com/openshift/ocm-container/pkg/engine"
	"github.com/openshift/ocm-container/pkg/features"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/afero"
	"github.com/spf13/viper"
)

const (
	FeatureFlagName = "no-rosa-boundary"
	FlagHelpMessage = "Disable rosa-boundary configuration mounting"

	rosaBoundaryConfigDir  = ".config/rosa-boundary"
	rosaBoundaryConfigDest = "/root/.config/rosa-boundary"
)

type config struct {
	Enabled   bool   `mapstructure:"enabled"`
	ConfigDir string `mapstructure:"config_dir"`
	MountOpts string `mapstructure:"config_mount"`
}

func newConfigWithDefaults() *config {
	config := config{}
	config.Enabled = true
	config.ConfigDir = rosaBoundaryConfigDir
	config.MountOpts = "rw"
	return &config
}

func (cfg *config) validate() error {
	validMountOptions := []string{
		"ro",
		"rw",
		"z",
		"Z",
		"ro,z",
		"ro,Z",
		"rw,z",
		"rw,Z",
	}
	if !slices.Contains(validMountOptions, cfg.MountOpts) {
		return fmt.Errorf("invalid mount option. Valid options are %s", validMountOptions)
	}
	return nil
}

type Feature struct {
	config *config

	userHasConfig bool
	afs           *afero.Afero
}

func (f *Feature) Enabled() bool {
	if !f.config.Enabled {
		log.Debugf("rosa-boundary disabled via config")
		return false
	}
	if viper.IsSet(FeatureFlagName) {
		log.Debugf("rosa-boundary disabled via flag")
		return false
	}
	return true
}

func (f *Feature) ExitOnError() bool {
	return false
}

func (f *Feature) Configure() error {
	cfg := newConfigWithDefaults()

	if !viper.IsSet("features.rosaBoundary") {
		f.config = cfg
		return nil
	}

	f.userHasConfig = true
	err := viper.UnmarshalKey("features.rosaBoundary", &cfg)
	if err != nil {
		return err
	}

	f.config = cfg
	err = cfg.validate()
	if err != nil {
		return err
	}

	return nil
}

func (f *Feature) Initialize() (features.OptionSet, error) {
	opts := features.NewOptionSet()

	configPath, err := f.resolveConfigDir()
	if err != nil {
		return opts, err
	}

	opts.AddVolumeMount(engine.VolumeMount{
		Source:       configPath,
		Destination:  rosaBoundaryConfigDest,
		MountOptions: f.config.MountOpts,
	})

	return opts, nil
}

func (f *Feature) resolveConfigDir() (string, error) {
	filepath := f.config.ConfigDir
	if filepath == "" {
		return "", fmt.Errorf("no config dir provided")
	}

	// Check absolute path first
	_, err := f.afs.Stat(filepath)
	if err == nil {
		log.Debugf("using %s for rosa-boundary config dir", filepath)
		return filepath, nil
	}

	// Try $HOME-relative path
	path := os.Getenv("HOME") + "/" + filepath
	_, err = f.afs.Stat(path)
	if err == nil {
		log.Debugf("using %s for rosa-boundary config dir", path)
		return path, nil
	}

	// Directory doesn't exist — create it so config init can write to it
	log.Debugf("creating rosa-boundary config dir: %s", path)
	err = f.afs.MkdirAll(path, 0700)
	if err != nil {
		return "", fmt.Errorf("could not create rosa-boundary config dir %s: %v", path, err)
	}

	return path, nil
}

func (f *Feature) HandleError(err error) {
	if f.userHasConfig {
		log.Warnf("Error initializing rosa-boundary functionality: %v", err)
	}
	log.Debugf("Error initializing rosa-boundary functionality: %v", err)
}

func init() {
	f := Feature{
		afs: &afero.Afero{Fs: afero.NewOsFs()},
	}
	if err := features.Register("rosaBoundary", &f); err != nil {
		panic(err)
	}
}
