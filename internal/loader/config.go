package loader

import (
	"time"

	"github.com/mrzizik/gopulse/internal/models"
)

type Config struct {
	Workers        int               `yaml:"workers"`
	DefaultTimeout time.Duration     `yaml:"defaultTimeout"`
	Endpoints      []models.Endpoint `yaml:"endpoints"`
}
