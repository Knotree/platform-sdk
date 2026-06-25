package client

// DefaultPublicBaseURL is the production CDN/public host for signed image URLs.
const DefaultPublicBaseURL = "https://apis.knotree.com"

// Option configures a Client.
type Option func(*Client)

// WithPublicBaseURL sets the CDN/public host used by SignImageURL.
// Defaults to DefaultPublicBaseURL when omitted.
func WithPublicBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.publicBaseURL = baseURL
	}
}