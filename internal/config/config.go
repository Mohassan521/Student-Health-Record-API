package config

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type HTTPServer struct {
	Address string `yaml:"address" env-required: "true" `
}

// env-default: "production"

type Config struct {
	Env         string `yaml:"env" env:"ENV" env-required:"true"  `
	StoragePath string `yaml:"storage_path" env-required:"true"`
	Postgresql string `yaml:"postgresql_dsn" env-required:"true"`
	HTTPServer  `yaml:"http_server"`
}

// what is a config file
// A config file (configuration file) is a simple file (often .yaml, .json, .env, or .toml) used to store settings and values 
// that your program/app needs to run.

// Think of it like a file where you write down instructions for your app:

// What database to connect to

// What port to run on

// Which third-party services to use

// API keys, secrets, timeouts, etc.


// this function is meant to make sure a config file path is given and the file actually exists.
// why returned pointer: Instead of copying the whole config struct (which may be large), we just return the address — saves memory and CPU
// It's common in Go to return a pointer for config structs, especially when they’re passed around
func MustLoad() *Config {
	// first install cleanenv package from github
	var configPath string

	if configPath == "" {
		flags := flag.String("config", "" , "path to the configuration file")
		flag.Parse()

		configPath = *flags

		if configPath == "" {
			log.Fatal("config path is not set")
		}
	}

	// stat method: provides the fileInfo of file, we ga

	if _ , err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file does not exist: %s", configPath)
	}

	var cfg Config

	error := cleanenv.ReadConfig(configPath, &cfg)
	if error != nil {
		log.Fatalf("can not read config file: %s", error.Error())
	}

	return &cfg
}