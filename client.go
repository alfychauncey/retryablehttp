package retryablehttp

import (
	"context"
	"errors"
	"net/http"
)

// ... existing code ...

func (c *Client) Do(req *Request) (*http.Response, error) {
	for i := 0; i <= c.RetryMax; i++ {
		resp, err := c.HTTPClient.Do(req.Request)

		// Check if context is done
		if req.Context().Err() != nil {
			return nil, req.Context().Err()
		}

		if err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil, err
			}
			// ... existing retry logic ...
		}
		// ... existing success logic ...
	}
	return nil, nil
}