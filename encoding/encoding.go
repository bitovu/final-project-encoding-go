package encoding

import (
	"encoding/json"
	"os"

	"github.com/hive-bootcamp/final-project-encoding-go/models"
	"gopkg.in/yaml.v3"
)

// JSONData тип для перекодирования из JSON в YAML
type JSONData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// YAMLData тип для перекодирования из YAML в JSON
type YAMLData struct {
	DockerCompose *models.DockerCompose
	FileInput     string
	FileOutput    string
}

// MyEncoder интерфейс для структур YAMLData и JSONData
type MyEncoder interface {
	Encoding() error
}

// Encoding перекодирует файл из JSON в YAML
func (j *JSONData) Encoding() error {
	jsonFile, err := os.ReadFile(j.FileInput)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(jsonFile, &j.DockerCompose); err != nil {
		return err
	}
	yamlData, err := yaml.Marshal(j.DockerCompose)
	if err != nil {
		return err
	}
	os.WriteFile(j.FileOutput, yamlData, 0644)
	return nil
}

// Encoding перекодирует файл из YAML в JSON
func (y *YAMLData) Encoding() error {
	// Ниже реализуйте метод
	yamlFile, err := os.ReadFile(y.FileInput)
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(yamlFile, &y.DockerCompose); err != nil {
		return err
	}
	jsonData, err := json.Marshal(y.DockerCompose)
	if err != nil {
		return err
	}
	os.WriteFile(y.FileOutput, jsonData, 0644)
	return nil
}
