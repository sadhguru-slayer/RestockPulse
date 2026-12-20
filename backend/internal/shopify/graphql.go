package shopify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const apiVersion = "2025-10"

// Client is a lightweight Shopify Admin GraphQL client.
type Client struct {
	httpClient *http.Client
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 12 * time.Second},
	}
}

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables,omitempty"`
}

type graphQLResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

func (c *Client) DoGraphQL(ctx context.Context, shop, accessToken, query string, vars map[string]any, out any) error {
	if shop == "" || accessToken == "" {
		return fmt.Errorf("shop and accessToken are required")
	}

	body, err := json.Marshal(graphQLRequest{Query: query, Variables: vars})
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf("https://%s/admin/api/%s/graphql.json", shop, apiVersion)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Shopify-Access-Token", accessToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("graphql request: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("graphql http %d: %s", resp.StatusCode, string(respBytes))
	}

	var gqlResp graphQLResponse
	if err := json.Unmarshal(respBytes, &gqlResp); err != nil {
		return fmt.Errorf("decode graphql response: %w", err)
	}
	if len(gqlResp.Errors) > 0 {
		return fmt.Errorf("graphql error: %s", gqlResp.Errors[0].Message)
	}
	if out != nil && len(gqlResp.Data) > 0 {
		if err := json.Unmarshal(gqlResp.Data, out); err != nil {
			return fmt.Errorf("decode graphql data: %w", err)
		}
	}
	return nil
}

type ActiveSubscription struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

func (c *Client) GetActiveSubscriptions(ctx context.Context, shop, accessToken string) ([]ActiveSubscription, error) {
	const q = `
		query {
			currentAppInstallation {
				activeSubscriptions {
					id
					name
					status
				}
			}
		}
	`
	var res struct {
		CurrentAppInstallation struct {
			ActiveSubscriptions []ActiveSubscription `json:"activeSubscriptions"`
		} `json:"currentAppInstallation"`
	}
	if err := c.DoGraphQL(ctx, shop, accessToken, q, nil, &res); err != nil {
		return nil, err
	}
	return res.CurrentAppInstallation.ActiveSubscriptions, nil
}

func (c *Client) CreateAppSubscription(ctx context.Context, shop, accessToken, returnURL string, testMode bool) (confirmationURL, subscriptionID string, err error) {
	const m = `
		mutation AppSubscriptionCreate($name: String!, $returnUrl: URL!, $trialDays: Int!, $test: Boolean!, $lineItems: [AppSubscriptionLineItemInput!]!) {
			appSubscriptionCreate(name: $name, returnUrl: $returnUrl, trialDays: $trialDays, test: $test, lineItems: $lineItems) {
				confirmationUrl
				appSubscription {
					id
					status
				}
				userErrors {
					field
					message
				}
			}
		}
	`
	vars := map[string]any{
		"name":      "RestockPulse Pro",
		"returnUrl": returnURL,
		"trialDays": 7,
		"test":      testMode,
		"lineItems": []map[string]any{
			{
				"plan": map[string]any{
					"appRecurringPricingDetails": map[string]any{
						"price": map[string]any{
							"amount":       19.00,
							"currencyCode": "USD",
						},
						"interval": "EVERY_30_DAYS",
					},
				},
			},
		},
	}

	var res struct {
		AppSubscriptionCreate struct {
			ConfirmationURL string `json:"confirmationUrl"`
			AppSubscription *struct {
				ID     string `json:"id"`
				Status string `json:"status"`
			} `json:"appSubscription"`
			UserErrors []struct {
				Field   []string `json:"field"`
				Message string   `json:"message"`
			} `json:"userErrors"`
		} `json:"appSubscriptionCreate"`
	}
	if err := c.DoGraphQL(ctx, shop, accessToken, m, vars, &res); err != nil {
		return "", "", err
	}
	if len(res.AppSubscriptionCreate.UserErrors) > 0 {
		return "", "", fmt.Errorf("billing error: %s", res.AppSubscriptionCreate.UserErrors[0].Message)
	}
	subID := ""
	if res.AppSubscriptionCreate.AppSubscription != nil {
		subID = res.AppSubscriptionCreate.AppSubscription.ID
	}
	return res.AppSubscriptionCreate.ConfirmationURL, subID, nil
}

type VariantInfo struct {
	ProductID       string
	VariantID       string
	InventoryItemID string
	ProductTitle    string
	VariantTitle    string
	ProductHandle   string
	ImageURL        string
}

func (c *Client) GetVariantByID(ctx context.Context, shop, accessToken, variantID string) (*VariantInfo, error) {
	gid := variantID
	if !strings.HasPrefix(gid, "gid://") {
		gid = "gid://shopify/ProductVariant/" + variantID
	}

	const q = `
		query GetVariant($id: ID!) {
			productVariant(id: $id) {
				id
				title
				image { url }
				inventoryItem { id }
				product {
					id
					title
					handle
					featuredMedia {
						preview {
							image { url }
						}
					}
				}
			}
		}
	`
	var res struct {
		ProductVariant *struct {
			ID    string `json:"id"`
			Title string `json:"title"`
			Image *struct {
				URL string `json:"url"`
			} `json:"image"`
			InventoryItem *struct {
				ID string `json:"id"`
			} `json:"inventoryItem"`
			Product struct {
				ID            string `json:"id"`
				Title         string `json:"title"`
				Handle        string `json:"handle"`
				FeaturedMedia *struct {
					Preview *struct {
						Image *struct {
							URL string `json:"url"`
						} `json:"image"`
					} `json:"preview"`
				} `json:"featuredMedia"`
			} `json:"product"`
		} `json:"productVariant"`
	}

	if err := c.DoGraphQL(ctx, shop, accessToken, q, map[string]any{"id": gid}, &res); err != nil {
		return nil, err
	}
	if res.ProductVariant == nil {
		return nil, fmt.Errorf("variant %s not found", variantID)
	}

	pv := res.ProductVariant
	info := &VariantInfo{
		ProductID:     ExtractNumericID(pv.Product.ID),
		VariantID:     ExtractNumericID(pv.ID),
		ProductTitle:  pv.Product.Title,
		VariantTitle:  pv.Title,
		ProductHandle: pv.Product.Handle,
	}
	if pv.InventoryItem != nil {
		info.InventoryItemID = ExtractNumericID(pv.InventoryItem.ID)
	}
	if pv.Image != nil {
		info.ImageURL = pv.Image.URL
	} else if pv.Product.FeaturedMedia != nil && pv.Product.FeaturedMedia.Preview != nil && pv.Product.FeaturedMedia.Preview.Image != nil {
		info.ImageURL = pv.Product.FeaturedMedia.Preview.Image.URL
	}
	return info, nil
}

// ExtractNumericID strips Shopify GID prefixes (e.g. "gid://shopify/ProductVariant/123" -> "123").
func ExtractNumericID(gid string) string {
	if idx := strings.LastIndex(gid, "/"); idx >= 0 {
		return gid[idx+1:]
	}
	return gid
}
