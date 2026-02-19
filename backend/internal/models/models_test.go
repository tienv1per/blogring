package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPost_TableName(t *testing.T) {
	post := Post{}
	assert.Equal(t, "posts", post.TableName())
}

func TestTag_TableName(t *testing.T) {
	tag := Tag{}
	assert.Equal(t, "tags", tag.TableName())
}

func TestCategory_TableName(t *testing.T) {
	cat := Category{}
	assert.Equal(t, "categories", cat.TableName())
}

func TestSeries_TableName(t *testing.T) {
	s := Series{}
	assert.Equal(t, "series", s.TableName())
}

func TestReference_TableName(t *testing.T) {
	ref := Reference{}
	assert.Equal(t, "post_references", ref.TableName())
}

func TestPostVersion_TableName(t *testing.T) {
	pv := PostVersion{}
	assert.Equal(t, "post_versions", pv.TableName())
}
