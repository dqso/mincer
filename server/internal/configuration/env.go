package configuration

import "log/slog"

type envModel struct {
	LogLevel slog.Level `env:"LOG_LEVEL" envDefault:"info"`

	RestAddress string `env:"REST_ADDRESS,notEmpty" envDefault:"0.0.0.0:8080"`

	PprofAddress string `env:"PPROF_ADDRESS" envDefault:""`

	NCPort             int        `env:"NC_PORT,notEmpty" envDefault:"12345"`
	NCPrivateKey       PrivateKey `env:"NC_PRIVATE_KEY_FILE,file,required"`
	NCMaxClients       int        `env:"NC_MAX_CLIENTS,notEmpty" envDefault:"256"`
	NCRequestPerSecond int        `env:"NC_REQUEST_PER_SECOND,notEmpty" envDefault:"60"`
}

func (c Config) LogLevel() slog.Level { return c.env.LogLevel }

func (c Config) RestAddress() string { return c.env.RestAddress }

func (c Config) PprofAddress() string { return c.env.PprofAddress }

func (c Config) NCPort() int             { return c.env.NCPort }
func (c Config) NCPrivateKey() []byte    { return c.env.NCPrivateKey }
func (c Config) NCMaxClients() int       { return c.env.NCMaxClients }
func (c Config) NCRequestPerSecond() int { return c.env.NCRequestPerSecond }
