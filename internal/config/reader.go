package config

import (
	"bytes"
	"encoding/json"
	"path"

	log "github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

func newReaderFromPath(pathname string) Reader {
	switch path.Ext(pathname) {
	case ".json":
		return Json{}
	case ".yaml", ".yml":
		return Yaml{}
	default:
		log.Warnf("未知配置类型 %q，使用 yaml 进行解析", pathname)
		return Yaml{}
	}
}

type Reader interface {
	Marshal(v any) ([]byte, error)
	Unmarshal(data []byte, v any) error
}

type Json struct{}

func (Json) Marshal(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}

func (Json) Unmarshal(data []byte, v any) error {
	jsonDecoder := json.NewDecoder(bytes.NewReader(data))
	jsonDecoder.UseNumber()
	return jsonDecoder.Decode(v)
}

type Yaml struct{}

func (Yaml) Marshal(v any) ([]byte, error) {
	return yaml.Marshal(v)
}

func (Yaml) Unmarshal(data []byte, v any) error {
	return yaml.Unmarshal(data, v)
}
