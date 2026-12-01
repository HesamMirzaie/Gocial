package store

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type PaginatedFeedQuery struct {
	Limit  int       `json:"limit" validate:"gte=1,lte=20"`
	Offset int       `json:"offset" validate:"gte=0"`
	Sort   string    `json:"sort" validate:"oneof=asc desc"`
	Tags   []string  `json:"tags" validate:"max=5"`
	Search string    `json:"search" validate:"max=100"`
	Since  time.Time `json:"since"`
	Until  time.Time `json:"until"`
}

func (fq PaginatedFeedQuery) Parse(r *http.Request) (PaginatedFeedQuery, error) {
	qs := r.URL.Query()

	limit := qs.Get("limit")
	if limit != "" {
		l, err := strconv.Atoi(limit)
		if err != nil {
			return fq, err
		}

		fq.Limit = l
	}

	offset := qs.Get("offset")
	if offset != "" {
		l, err := strconv.Atoi(offset)
		if err != nil {
			return fq, err
		}

		fq.Offset = l
	}

	sort := qs.Get("sort")
	if sort != "" {
		fq.Sort = sort
	}

	tags := qs.Get("tags")
	if tags != "" {
		fq.Tags = strings.Split(tags, ",")
	} else {
		fq.Tags = []string{}
	}

	search := qs.Get("search")
	if search != "" {
		fq.Search = search
	}

	for _, bound := range []struct {
		name  string
		value *time.Time
	}{{"since", &fq.Since}, {"until", &fq.Until}} {
		if raw := qs.Get(bound.name); raw != "" {
			parsed, err := time.Parse(time.DateTime, raw)
			if err != nil {
				parsed, err = time.Parse(time.RFC3339, raw)
			}
			if err != nil {
				return fq, fmt.Errorf("invalid %s timestamp", bound.name)
			}
			*bound.value = parsed
		}
	}
	if !fq.Since.IsZero() && !fq.Until.IsZero() && fq.Since.After(fq.Until) {
		return fq, fmt.Errorf("since must be at or before until")
	}
	return fq, nil
}
