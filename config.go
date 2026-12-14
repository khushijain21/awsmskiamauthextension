package awsmskiamauth

import "errors"

type Config struct {
	Region string `mapstructure:"region"`
}

func (c *Config) Validate() error {
	if c.Region == "" {
		return errors.New("region is required")
	}
	return nil
}
