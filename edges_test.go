package gonduit

import (
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/thought-machine/gonduit/core"
	"github.com/thought-machine/gonduit/requests"
	"github.com/thought-machine/gonduit/test/server"
)

func TestEdgeSearchCursor(t *testing.T) {
	tests := []struct {
		name       string
		after      interface{}
		before     interface{}
		wantAfter  string
		wantBefore string
	}{
		{
			name:       "string cursors",
			after:      "cursor-after",
			before:     "cursor-before",
			wantAfter:  "cursor-after",
			wantBefore: "cursor-before",
		},
		{
			name:       "null cursors",
			after:      nil,
			before:     nil,
			wantAfter:  "",
			wantBefore: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := server.New()
			defer s.Close()
			s.RegisterCapabilities()
			s.RegisterMethod("edge.search", 200, gin.H{
				"result": gin.H{
					"data": []interface{}{},
					"cursor": gin.H{
						"limit":  1,
						"after":  tt.after,
						"before": tt.before,
					},
				},
			})

			c, err := Dial(s.GetURL(), &core.ClientOptions{
				APIToken: "some-token",
			})
			if !assert.NoError(t, err) {
				return
			}

			resp, err := c.EdgeSearch(requests.EdgeSearchRequest{
				SourcePhids: []string{"PHID-TASK-test"},
				Types:       []string{"task.depends-on"},
				Limit:       1,
			})
			if !assert.NoError(t, err) {
				return
			}

			assert.Equal(t, tt.wantAfter, resp.Cursor.After)
			assert.Equal(t, tt.wantBefore, resp.Cursor.Before)
		})
	}
}
