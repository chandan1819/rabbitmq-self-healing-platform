package config

import (
	"io/ioutil"
	"path/filepath"

	"decision-engine/internal/engine"
	"gopkg.in/yaml.v3"
)

// LoadRules loads rules from a YAML file
func LoadRules(configPath string) ([]engine.Rule, error) {
	absPath, err := filepath.Abs(configPath)
	if err != nil {
		return nil, err
	}

	data, err := ioutil.ReadFile(absPath)
	if err != nil {
		return nil, err
	}

	var ruleSet engine.RuleSet
	if err := yaml.Unmarshal(data, &ruleSet); err != nil {
		return nil, err
	}

	return ruleSet.Rules, nil
}

// LoadDefaultRules loads the default rules configuration
func LoadDefaultRules() ([]engine.Rule, error) {
	return LoadRules("internal/config/rules.yaml")
}