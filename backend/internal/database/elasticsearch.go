package database

import (
	"github.com/blogring/backend/internal/config"
	"github.com/elastic/go-elasticsearch/v8"
)

func NewElasticSearch(cfg *config.ElasticSearchConfig) (*elasticsearch.Client, error) {
	es, err := elasticsearch.NewClient(elasticsearch.Config{
		Addresses: cfg.Addresses,
	})
	if err != nil {
		return nil, err
	}

	_, err = es.Ping()
	if err != nil {
		return nil, err
	}

	return es, nil
}
