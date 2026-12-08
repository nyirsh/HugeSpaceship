package config

import (
	"github.com/cristalhq/aconfig"
	"github.com/cristalhq/aconfig/aconfigyaml"
	"os"
)

// Config is the struct that contains all the global service config for the various components of the application
type Config struct {
	ListenAddr string `default:"0.0.0.0:10060" usage:"The listen address for the HTTP server" env:"LISTEN_ADDR"`
	Database   struct {
		Host     string `required:"true"`
		Port     uint16 `required:"true"`
		Username string `required:"true"`
		Password string `required:"true"`
		Database string `required:"true" usage:"The Database to use"`
		// Shown as the connection's application_name in PostgreSQL, e.g. in pg_stat_activity
		ApplicationName string `default:"HugeSpaceship" usage:"The name the server's connections show in PostgreSQL"`
	} `usage:"Config for a postgresql database" env:"DB"`
	GameAPI        GameAPIConfig `usage:"Config for the game api" env:"GAME_API"`
	ResourceServer struct {
		ResourcesRequireAuth bool `default:"false"`
		Backend              string

		// S3/Object store connection info
		Endpoint        string
		BucketName      string
		Region          string
		AccessKeyID     string
		AccessKeySecret string

		// File store info
		ResourcePath string

		CacheResources bool   `default:"false"`
		CacheLocation  string `default:"./r"`
	}
	Website struct {
		Enabled              bool   `default:"true"`
		UseEmbeddedResources bool   `default:"true"`
		WebRoot              string `env:"WEBROOT"`
	}
	Log struct {
		LogFile     string `default:""`
		Level       string `default:"info"`
		JSONLogging bool   `default:"false"`
		DebugInfo   bool   `default:"false"`
	}
}

// GameAPIConfig is the game API's config
type GameAPIConfig struct {
	EnforceDigest      bool   `default:"false"`
	DigestKey          string `env:"DIGEST_KEY"`
	AlternateDigestKey string `env:"ALTERNATE_DIGEST_KEY"`
	// The game API's URL as games reach it, sent as the title storage URL
	ExternalURL string `env:"EXTERNAL_URL" usage:"The game API's public URL, e.g. https://lbp.example.com/api/LBP_XML (default: from each request)"`
	// Sent as network_settings.nws' CDNHostName: a bare host name, which the game looks up as it is.
	// When empty, it's the game API's host name
	CDNHostName string `env:"CDN_HOST_NAME" usage:"The host name sent to games as CDNHostName, e.g. cdn.example.com (default: the game API's)"`
	// Words and phrases censored with asterisks in text players write in game, matched by whole word,
	// ignoring case
	FilteredWords []string `env:"FILTERED_WORDS" usage:"Words and phrases censored in text players write in game, e.g. word1,two words (default: none)"`
	// A word list file, one word or phrase per line, filtered as well as FilteredWords. It is read
	// again when the server gets SIGHUP
	FilteredWordsFile string `env:"FILTERED_WORDS_FILE" usage:"A file of words and phrases to censor, one per line, # for comments; reloaded on SIGHUP (default: none)"`
	// The PSP game versions allowed to connect, as the game sends them in its X-exe-v and X-data-v
	// headers. Empty allows every version
	PSPExeVersions  []string `env:"PSP_EXE_VERSIONS" usage:"PSP executable versions (X-exe-v) allowed to connect, e.g. v1,v2 (default: all)"`
	PSPDataVersions []string `env:"PSP_DATA_VERSIONS" usage:"PSP data versions (X-data-v) allowed to connect, e.g. v1,v2 (default: all)"`
	// A text file holding the message the game shows players after they log in. It is read again
	// when the server gets SIGHUP. Empty, or an empty file, shows nothing
	AnnouncementFile string `env:"ANNOUNCEMENT_FILE" usage:"A text file with the message shown to players after they log in; reloaded on SIGHUP (default: none)"`
	// Whether players can comment on and review levels. Games don't let a level's creator choose
	// when publishing, so the server decides for every level
	LevelCommentsEnabled bool `default:"true" env:"LEVEL_COMMENTS_ENABLED" usage:"Whether players can comment on levels"`
	LevelReviewsEnabled  bool `default:"true" env:"LEVEL_REVIEWS_ENABLED" usage:"Whether players can review levels"`
}

var CfgPriority = []string{
	"/usr/share/hugespaceship/config.yaml",
	"/usr/local/share/hugespaceship/config.yaml",
	"/etc/hugespaceship/config.yaml",
	"./config.yaml",
}

// LoadConfig loads the configuration from various locations and returns a pointer to a Config struct
func LoadConfig(skipEnv bool) (*Config, error) {

	cfg := Config{}

	loader := aconfig.LoaderFor(&cfg, aconfig.Config{
		SkipEnv:   skipEnv,
		EnvPrefix: "HS",

		Files: CfgPriority,
		FileDecoders: map[string]aconfig.FileDecoder{
			".yaml": aconfigyaml.New(),
		},
	})

	flag := loader.Flags()

	err := flag.Parse(os.Args[1:])
	if err != nil {
		return nil, err
	}

	err = loader.Load()

	return &cfg, err
}
