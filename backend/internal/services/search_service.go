package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/elastic/go-elasticsearch/v8"
)

type SearchService struct {
	es    *elasticsearch.Client
	index string
}

type SearchResult struct {
	ID         uint64              `json:"id"`
	Title      string              `json:"title"`
	Slug       string              `json:"slug"`
	Excerpt    string              `json:"excerpt"`
	Tags       []string            `json:"tags"`
	Category   string              `json:"category"`
	Difficulty string              `json:"difficulty"`
	AdminName  string              `json:"admin_name"`
	Highlight  map[string][]string `json:"highlight,omitempty"`
}

type SearchResponse struct {
	Results []SearchResult `json:"results"`
	Total   int64          `json:"total"`
}

func NewSearchService(es *elasticsearch.Client) *SearchService {
	return &SearchService{
		es:    es,
		index: "blogring_posts",
	}
}

func (s *SearchService) EnsureIndex(ctx context.Context) error {
	res, err := s.es.Indices.Exists([]string{s.index})
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode == 200 {
		return nil
	}

	mapping := map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"title":        map[string]string{"type": "text", "analyzer": "english"},
				"content":      map[string]string{"type": "text", "analyzer": "english"},
				"excerpt":      map[string]string{"type": "text"},
				"tags":         map[string]string{"type": "keyword"},
				"category":     map[string]string{"type": "keyword"},
				"difficulty":   map[string]string{"type": "keyword"},
				"series":       map[string]string{"type": "keyword"},
				"admin_name":   map[string]string{"type": "text"},
				"published_at": map[string]string{"type": "date"},
				"slug":         map[string]string{"type": "keyword"},
			},
		},
	}

	body, err := json.Marshal(mapping)
	if err != nil {
		return err
	}

	createRes, err := s.es.Indices.Create(
		s.index,
		s.es.Indices.Create.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return err
	}
	defer createRes.Body.Close()

	if createRes.IsError() {
		return fmt.Errorf("error creating index: %s", createRes.String())
	}

	return nil
}

type PostDocument struct {
	ID          uint64   `json:"id"`
	Title       string   `json:"title"`
	Slug        string   `json:"slug"`
	Content     string   `json:"content"`
	Excerpt     string   `json:"excerpt"`
	Tags        []string `json:"tags"`
	Category    string   `json:"category"`
	Difficulty  string   `json:"difficulty"`
	Series      string   `json:"series"`
	AdminName   string   `json:"admin_name"`
	PublishedAt string   `json:"published_at"`
}

func (s *SearchService) IndexPost(ctx context.Context, doc PostDocument) error {
	body, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	res, err := s.es.Index(
		s.index,
		bytes.NewReader(body),
		s.es.Index.WithDocumentID(fmt.Sprintf("%d", doc.ID)),
		s.es.Index.WithContext(ctx),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("error indexing document: %s", res.String())
	}

	return nil
}

func (s *SearchService) DeletePost(ctx context.Context, id uint64) error {
	res, err := s.es.Delete(
		s.index,
		fmt.Sprintf("%d", id),
		s.es.Delete.WithContext(ctx),
	)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	return nil
}

func (s *SearchService) Search(ctx context.Context, query string, tags, category, difficulty string, page, pageSize int) (*SearchResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 50 {
		pageSize = 10
	}

	from := (page - 1) * pageSize

	// Build query
	must := []map[string]interface{}{}
	filter := []map[string]interface{}{}

	if query != "" {
		must = append(must, map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  query,
				"fields": []string{"title^3", "content", "excerpt^2"},
			},
		})
	}

	if tags != "" {
		tagList := strings.Split(tags, ",")
		for _, t := range tagList {
			filter = append(filter, map[string]interface{}{
				"term": map[string]string{"tags": strings.TrimSpace(t)},
			})
		}
	}

	if category != "" {
		filter = append(filter, map[string]interface{}{
			"term": map[string]string{"category": category},
		})
	}

	if difficulty != "" {
		filter = append(filter, map[string]interface{}{
			"term": map[string]string{"difficulty": difficulty},
		})
	}

	esQuery := map[string]interface{}{
		"from": from,
		"size": pageSize,
		"query": map[string]interface{}{
			"bool": map[string]interface{}{
				"must":   must,
				"filter": filter,
			},
		},
		"highlight": map[string]interface{}{
			"fields": map[string]interface{}{
				"title":   map[string]interface{}{},
				"content": map[string]interface{}{"fragment_size": 200, "number_of_fragments": 3},
				"excerpt": map[string]interface{}{},
			},
		},
	}

	body, err := json.Marshal(esQuery)
	if err != nil {
		return nil, err
	}

	res, err := s.es.Search(
		s.es.Search.WithContext(ctx),
		s.es.Search.WithIndex(s.index),
		s.es.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("search error: %s", res.String())
	}

	var result struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				Source    PostDocument        `json:"_source"`
				Highlight map[string][]string `json:"highlight"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	searchResults := make([]SearchResult, 0, len(result.Hits.Hits))
	for _, hit := range result.Hits.Hits {
		sr := SearchResult{
			ID:         hit.Source.ID,
			Title:      hit.Source.Title,
			Slug:       hit.Source.Slug,
			Excerpt:    hit.Source.Excerpt,
			Tags:       hit.Source.Tags,
			Category:   hit.Source.Category,
			Difficulty: hit.Source.Difficulty,
			AdminName:  hit.Source.AdminName,
			Highlight:  hit.Highlight,
		}
		searchResults = append(searchResults, sr)
	}

	return &SearchResponse{
		Results: searchResults,
		Total:   result.Hits.Total.Value,
	}, nil
}
