package webdrv

type Engine string

const (
	EngineNginx  Engine = "nginx"
	EngineApache Engine = "apache"
)

type Runtime string

const (
	RuntimePHP    Runtime = "php"
	RuntimeNodeJS Runtime = "nodejs"
	RuntimeStatic Runtime = "static"
	RuntimeProxy  Runtime = "proxy"
)

type VhostSpec struct {
	Domain         string
	Aliases        []string
	User           string
	DocRoot        string
	Engine         Engine
	Runtime        Runtime
	RuntimeVersion string // e.g. "8.2", "8.3", "20"
	PHPSocketPath  string // used when Runtime == RuntimePHP
	ProxyPort      int    // used when Runtime == RuntimeNodeJS or RuntimeProxy
	SSLEnabled     bool
	SSLCertPath    string
	SSLKeyPath     string
}

// WebEngineDriver abstracts Nginx and Apache virtual host management.
type WebEngineDriver interface {
	Name() Engine
	CreateVhost(spec VhostSpec) error
	DeleteVhost(domain string) error
	TestConfig() error
	Reload() error
}
