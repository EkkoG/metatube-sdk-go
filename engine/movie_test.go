package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/metatube-community/metatube-sdk-go/model"
)

func makeSearchResult(provider, id, num, title string) *model.MovieSearchResult {
	return &model.MovieSearchResult{
		ID:       id,
		Number:   num,
		Title:    title,
		Provider: provider,
		Homepage: "https://example.com/" + id,
		ThumbURL: "https://example.com/" + id + ".jpg",
	}
}

func TestFilterMatchingMovieResults(t *testing.T) {
	t.Run("rejects DUGA fuzzy garbage and wrong JavBus numbers", func(t *testing.T) {
		raw := []*model.MovieSearchResult{
			makeSearchResult("DUGA", "dreamticket-1344", "VDD-187", "wrong movie"),
			makeSearchResult("DUGA", "firststar-1968", "FIRSTSTAR-1968", "wrong movie 2"),
			makeSearchResult("JavBus", "KKV-1000", "KKV-1000", "wrong code"),
		}
		assert.Empty(t, filterMatchingMovieResults("SSIS-082", raw))
		assert.Empty(t, filterMatchingMovieResults("KV-100", raw))
	})

	t.Run("keeps genuine matching numbers across normalized formats", func(t *testing.T) {
		raw := []*model.MovieSearchResult{
			makeSearchResult("DUGA", "dreamticket-1399", "VDD-194", "wrong"),
			makeSearchResult("JAV321", "259luxu-427", "LUXU-427", "right"),
		}
		got := filterMatchingMovieResults("259LUXU-0427", raw)
		assert.Len(t, got, 1)
		assert.Equal(t, "JAV321", got[0].Provider)
		assert.Equal(t, "LUXU-427", got[0].Number)
	})

	t.Run("preserves free-text non-code searches", func(t *testing.T) {
		raw := []*model.MovieSearchResult{
			makeSearchResult("DUGA", "dreamticket-1399", "VDD-194", "title search hit"),
		}
		got := filterMatchingMovieResults("人妻の誘惑", raw)
		assert.Len(t, got, 1)
	})
}
