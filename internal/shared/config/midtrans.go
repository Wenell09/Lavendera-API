package config

type MidtransConfig struct {
	ServerKey    string
	IsProduction bool
}

func NewMidtransConfig() MidtransConfig {
	return MidtransConfig{
		ServerKey:    ENV.MidtransServerKey,
		IsProduction: ENV.MidtransIsProduction,
	}
}
