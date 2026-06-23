package client

// Option configures a Client.
type Option func(*Client)

// WithPublicBaseURL sets the CDN/public host used by SignImageURL.
// Example: https://images.example.com
func WithPublicBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.publicBaseURL = baseURL
	}
}