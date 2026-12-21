package config

type MidtransConfig struct {
	ServerKey    string
	IsProduction bool
	FinishURL    string
}

func NewMidtransConfig() MidtransConfig {
	return MidtransConfig{
		ServerKey:    ENV.MidtransServerKey,
		IsProduction: ENV.MidtransIsProduction,
		FinishURL:    ENV.MidtransFinishURL,
	}
}
