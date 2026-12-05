package s3

import (
	"os"
)

type Config struct {
	AccessKey string
	SecretKey string
	Endpoint  string
	Bucket    string
	PublicURL string
}

func NewConfig() *Config {
	return &Config{
		AccessKey: os.Getenv("S3_ACCESS_KEY"),
		SecretKey: os.Getenv("S3_SECRET_KEY"),
		Endpoint:  os.Getenv("S3_ENDPOINT"),
		Bucket:    os.Getenv("S3_BUCKET"),
		PublicURL: os.Getenv("S3_PUBLIC_ENDPOINT"),
	}
}
