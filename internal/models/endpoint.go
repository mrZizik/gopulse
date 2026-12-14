// Package models give models for gopulse
package models

import "time"

type Endpoint struct {
	title    string        `yaml:"title"`
	url      string        `yaml:"url"`
	interval time.Duration `yaml:"interval"`
}

func NewEndpoint(title string, address string, interval time.Duration) Endpoint {
	return Endpoint{
		title:    title,
		url:      address,
		interval: interval,
	}
}
