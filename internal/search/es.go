package search

import (
	"github.com/elastic/go-elasticsearch/v8"
	"os"
)

var ESClient *elasticsearch.Client

func InitializeElasticsearchClient() {
	cfg := elasticsearch.Config{
		Addresses: []string{os.Getenv("ES_ADDR")},
	}
	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		panic(err)
	}
	ESClient = client
}

func GetESClient() *elasticsearch.Client {
	return ESClient
}
