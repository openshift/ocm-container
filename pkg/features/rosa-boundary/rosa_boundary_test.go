package rosaboundary

import (
	"os"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/afero"
	"github.com/spf13/viper"
)

var _ = Describe("Pkg/Features/RosaBoundary/RosaBoundary", func() {
	BeforeEach(func() {
		viper.Reset()
	})

	Context("Tests the config", func() {
		It("Builds the defaults correctly", func() {
			f := Feature{}
			err := f.Configure()
			Expect(err).To(BeNil())

			Expect(f.userHasConfig).To(BeFalse())
			Expect(f.config.Enabled).To(BeTrue())
			Expect(f.config.ConfigDir).To(Equal(rosaBoundaryConfigDir))
			Expect(f.config.MountOpts).To(Equal("rw"))
		})

		It("Overwrites defaults with viper config", func() {
			viper.Set("features.rosaBoundary", map[string]any{
				"enabled":      false,
				"config_dir":   "/custom/rosa-boundary",
				"config_mount": "ro",
			})
			f := Feature{}
			err := f.Configure()
			Expect(err).To(BeNil())

			Expect(f.userHasConfig).To(BeTrue())
			Expect(f.config.Enabled).To(BeFalse())
			Expect(f.config.ConfigDir).To(Equal("/custom/rosa-boundary"))
			Expect(f.config.MountOpts).To(Equal("ro"))
		})

		It("Returns an error when viper cannot unmarshal the config", func() {
			viper.Set("features.rosaBoundary", map[string]any{
				"enabled": "someString",
			})
			f := Feature{}
			err := f.Configure()
			Expect(err).ToNot(BeNil())
			Expect(err.Error()).To(ContainSubstring("decoding failed"))
		})

		It("Returns an error when validation fails due to invalid mount option", func() {
			viper.Set("features.rosaBoundary", map[string]any{
				"enabled":      true,
				"config_dir":   "/custom/rosa-boundary",
				"config_mount": "invalid-option",
			})
			f := Feature{}
			err := f.Configure()
			Expect(err).ToNot(BeNil())
			Expect(err.Error()).To(ContainSubstring("invalid mount option"))
		})
	})

	Context("Tests config.validate()", func() {
		DescribeTable("Valid mount options",
			func(mountOpt string) {
				cfg := config{Enabled: true, ConfigDir: rosaBoundaryConfigDir, MountOpts: mountOpt}
				err := cfg.validate()
				Expect(err).To(BeNil())
			},
			Entry("ro", "ro"),
			Entry("rw", "rw"),
			Entry("z", "z"),
			Entry("Z", "Z"),
			Entry("ro,z", "ro,z"),
			Entry("ro,Z", "ro,Z"),
			Entry("rw,z", "rw,z"),
			Entry("rw,Z", "rw,Z"),
		)

		DescribeTable("Invalid mount options",
			func(mountOpt string) {
				cfg := config{Enabled: true, ConfigDir: rosaBoundaryConfigDir, MountOpts: mountOpt}
				err := cfg.validate()
				Expect(err).ToNot(BeNil())
				Expect(err.Error()).To(ContainSubstring("invalid mount option"))
			},
			Entry("invalid option", "invalid"),
			Entry("empty option", ""),
		)
	})

	Context("Tests Feature.Enabled()", func() {
		It("Returns true when config is enabled and flag is not set", func() {
			f := Feature{config: &config{Enabled: true}}
			Expect(f.Enabled()).To(BeTrue())
		})

		It("Returns false when config is disabled", func() {
			f := Feature{config: &config{Enabled: false}}
			Expect(f.Enabled()).To(BeFalse())
		})

		It("Returns false when feature flag is set", func() {
			viper.Set(FeatureFlagName, true)
			f := Feature{config: &config{Enabled: true}}
			Expect(f.Enabled()).To(BeFalse())
		})

		It("Returns false when both config is disabled and flag is set", func() {
			viper.Set(FeatureFlagName, true)
			f := Feature{config: &config{Enabled: false}}
			Expect(f.Enabled()).To(BeFalse())
		})
	})

	Context("Tests Feature.ExitOnError()", func() {
		It("Returns false", func() {
			f := Feature{}
			Expect(f.ExitOnError()).To(BeFalse())
		})
	})

	Context("Tests Feature.Initialize()", func() {
		It("Returns OptionSet with volume mount when config dir exists", func() {
			afs := afero.Afero{Fs: afero.NewMemMapFs()}
			configPath := "/absolute/path/.config/rosa-boundary"

			err := afs.MkdirAll(configPath, 0700)
			Expect(err).To(BeNil())

			f := Feature{
				afs: &afs,
				config: &config{
					Enabled:   true,
					ConfigDir: configPath,
					MountOpts: "rw",
				},
			}

			opts, err := f.Initialize()
			Expect(err).To(BeNil())
			Expect(opts.Mounts).To(HaveLen(1))
			Expect(opts.Mounts[0].Source).To(Equal(configPath))
			Expect(opts.Mounts[0].Destination).To(Equal(rosaBoundaryConfigDest))
			Expect(opts.Mounts[0].MountOptions).To(Equal("rw"))
		})

		It("Finds config dir in HOME directory", func() {
			afs := afero.Afero{Fs: afero.NewMemMapFs()}
			homeDir := os.Getenv("HOME")
			configPath := homeDir + "/.config/rosa-boundary"

			err := afs.MkdirAll(configPath, 0700)
			Expect(err).To(BeNil())

			f := Feature{
				afs: &afs,
				config: &config{
					Enabled:   true,
					ConfigDir: rosaBoundaryConfigDir,
					MountOpts: "rw",
				},
			}

			opts, err := f.Initialize()
			Expect(err).To(BeNil())
			Expect(opts.Mounts).To(HaveLen(1))
			Expect(opts.Mounts[0].Source).To(Equal(configPath))
		})

		It("Creates config dir when it does not exist", func() {
			afs := afero.Afero{Fs: afero.NewMemMapFs()}
			homeDir := os.Getenv("HOME")
			expectedPath := homeDir + "/.config/rosa-boundary"

			f := Feature{
				afs: &afs,
				config: &config{
					Enabled:   true,
					ConfigDir: rosaBoundaryConfigDir,
					MountOpts: "rw",
				},
			}

			opts, err := f.Initialize()
			Expect(err).To(BeNil())
			Expect(opts.Mounts).To(HaveLen(1))
			Expect(opts.Mounts[0].Source).To(Equal(expectedPath))

			// Verify directory was created
			exists, err := afs.DirExists(expectedPath)
			Expect(err).To(BeNil())
			Expect(exists).To(BeTrue())
		})

		It("Returns error when config dir is empty string", func() {
			afs := afero.Afero{Fs: afero.NewMemMapFs()}

			f := Feature{
				afs: &afs,
				config: &config{
					Enabled:   true,
					ConfigDir: "",
					MountOpts: "rw",
				},
			}

			opts, err := f.Initialize()
			Expect(err).ToNot(BeNil())
			Expect(err.Error()).To(ContainSubstring("no config dir provided"))
			Expect(opts.Mounts).To(HaveLen(0))
		})

		It("Uses custom config dir when specified", func() {
			afs := afero.Afero{Fs: afero.NewMemMapFs()}
			customPath := "/custom/rosa-boundary"

			err := afs.MkdirAll(customPath, 0700)
			Expect(err).To(BeNil())

			f := Feature{
				afs: &afs,
				config: &config{
					Enabled:   true,
					ConfigDir: customPath,
					MountOpts: "rw",
				},
			}

			opts, err := f.Initialize()
			Expect(err).To(BeNil())
			Expect(opts.Mounts[0].Source).To(Equal(customPath))
		})

		DescribeTable("Mounts with various mount options",
			func(mountOpt string) {
				afs := afero.Afero{Fs: afero.NewMemMapFs()}
				configPath := "/test/.config/rosa-boundary"

				err := afs.MkdirAll(configPath, 0700)
				Expect(err).To(BeNil())

				f := Feature{
					afs: &afs,
					config: &config{
						Enabled:   true,
						ConfigDir: configPath,
						MountOpts: mountOpt,
					},
				}

				opts, err := f.Initialize()
				Expect(err).To(BeNil())
				Expect(opts.Mounts[0].MountOptions).To(Equal(mountOpt))
			},
			Entry("rw", "rw"),
			Entry("ro", "ro"),
			Entry("rw,z", "rw,z"),
			Entry("ro,Z", "ro,Z"),
		)
	})

	Context("Tests resolveConfigDir()", func() {
		It("Returns absolute path when it exists", func() {
			afs := afero.Afero{Fs: afero.NewMemMapFs()}
			absolutePath := "/absolute/path/.config/rosa-boundary"

			err := afs.MkdirAll(absolutePath, 0700)
			Expect(err).To(BeNil())

			f := Feature{
				afs:    &afs,
				config: &config{ConfigDir: absolutePath},
			}

			path, err := f.resolveConfigDir()
			Expect(err).To(BeNil())
			Expect(path).To(Equal(absolutePath))
		})

		It("Returns HOME-relative path when absolute doesn't exist", func() {
			afs := afero.Afero{Fs: afero.NewMemMapFs()}
			homeDir := os.Getenv("HOME")
			relativePath := ".config/rosa-boundary"
			fullPath := homeDir + "/" + relativePath

			err := afs.MkdirAll(fullPath, 0700)
			Expect(err).To(BeNil())

			f := Feature{
				afs:    &afs,
				config: &config{ConfigDir: relativePath},
			}

			path, err := f.resolveConfigDir()
			Expect(err).To(BeNil())
			Expect(path).To(Equal(fullPath))
		})

		It("Creates directory when not found in any location", func() {
			afs := afero.Afero{Fs: afero.NewMemMapFs()}
			homeDir := os.Getenv("HOME")
			expectedPath := homeDir + "/.config/rosa-boundary"

			f := Feature{
				afs:    &afs,
				config: &config{ConfigDir: rosaBoundaryConfigDir},
			}

			path, err := f.resolveConfigDir()
			Expect(err).To(BeNil())
			Expect(path).To(Equal(expectedPath))

			exists, err := afs.DirExists(expectedPath)
			Expect(err).To(BeNil())
			Expect(exists).To(BeTrue())
		})

		It("Returns error when config dir is empty", func() {
			afs := afero.Afero{Fs: afero.NewMemMapFs()}

			f := Feature{
				afs:    &afs,
				config: &config{ConfigDir: ""},
			}

			path, err := f.resolveConfigDir()
			Expect(err).ToNot(BeNil())
			Expect(err.Error()).To(ContainSubstring("no config dir provided"))
			Expect(path).To(Equal(""))
		})
	})

	Context("Tests Feature.HandleError()", func() {
		It("Does not panic when userHasConfig is true", func() {
			f := Feature{userHasConfig: true}
			Expect(func() {
				f.HandleError(os.ErrNotExist)
			}).NotTo(Panic())
		})

		It("Does not panic when userHasConfig is false", func() {
			f := Feature{userHasConfig: false}
			Expect(func() {
				f.HandleError(os.ErrNotExist)
			}).NotTo(Panic())
		})
	})
})
