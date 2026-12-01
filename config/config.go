// SPDX-License-Identifier: LGPL-3.0-or-later

package config

import (
	"fmt"
	"io"

	"time"

	yaml "gopkg.in/yaml.v2"
)

// maxSlugLength caps slug size since the value is repeated on every series
const maxSlugLength = 128

// Config represents the configuration for the exporter
type Config struct {
	// Measurements is the ids of measurements used as source for metrics generation
	Measurements         []Measurement    `yaml:"measurements"`
	HistogramBuckets     HistogramBuckets `yaml:"histogram_buckets"`
	FilterInvalidResults bool             `yaml:"filter_invalid_results"`
}

// HistogramBuckets defines buckets for several histograms
type HistogramBuckets struct {
	DNS        RttHistogramBucket `yaml:"dns,omitempty"`
	HTTP       RttHistogramBucket `yaml:"http,omitempty"`
	Ping       RttHistogramBucket `yaml:"ping,omitempty"`
	Traceroute RttHistogramBucket `yaml:"traceroute,omitempty"`
}

// RttHistogramBucket defines buckets for RTT histograms
type RttHistogramBucket struct {
	Rtt []float64 `yaml:"rtt"`
}

// Measurement represents config options for one measurement
type Measurement struct {
	ID string `yaml:"id"`
	// Slug is an optional, stable, operator-chosen label value exported as `slug`
	Slug    string        `yaml:"slug,omitempty"`
	Timeout time.Duration `yaml:"timeout,omitempty"`
}

// MeasurementIDs represents all IDs of configured measurements
func (c *Config) MeasurementIDs() []string {
	ids := make([]string, len(c.Measurements))
	for i, m := range c.Measurements {
		ids[i] = m.ID
	}

	return ids
}

// SlugFor returns the configured slug for a measurement ID (empty if none)
func (c *Config) SlugFor(id string) string {
	if c == nil {
		return ""
	}

	for _, m := range c.Measurements {
		if m.ID == id {
			return m.Slug
		}
	}

	return ""
}

func (c *Config) validate() error {
	for _, m := range c.Measurements {
		if m.Slug == "" {
			continue
		}

		if len(m.Slug) > maxSlugLength {
			return fmt.Errorf("slug for measurement %s is %d characters, maximum is %d", m.ID, len(m.Slug), maxSlugLength)
		}

	}

	return nil
}

// Load loads a config from a reader
func Load(r io.Reader) (*Config, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("could not load config: %v", err)
	}

	c := &Config{
		FilterInvalidResults: true,
	}
	if len(b) == 0 {
		return c, nil
	}

	err = yaml.Unmarshal(b, c)
	if err != nil {
		return nil, fmt.Errorf("could not parse config: %v", err)
	}

	if err := c.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %v", err)
	}

	return c, nil
}
