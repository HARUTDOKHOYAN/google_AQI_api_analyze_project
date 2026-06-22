package google

import (
	"context"
	"encoding/json"
)

// AddressValidationResult is the cleaned validate-address response returned to the
// service. The geocode coordinates are present only when Google could place the
// address; HasGeocode reports whether Lat/Lng are meaningful.
type AddressValidationResult struct {
	FormattedAddress       string          // result.address.formattedAddress
	Lat                    float64         // result.geocode.location.latitude
	Lng                    float64         // result.geocode.location.longitude
	HasGeocode             bool            // true when result.geocode.location was present
	AddressComplete        bool            // result.verdict.addressComplete
	HasUnconfirmedComponen bool            // result.verdict.hasUnconfirmedComponents
	Raw                    json.RawMessage // full response, for audit / future re-mapping
}

// locAddrValResponse mirrors the Address Validation validateAddress response.
type locAddrValResponse struct {
	Result struct {
		Address struct {
			FormattedAddress string `json:"formattedAddress"`
		} `json:"address"`
		Geocode struct {
			Location *struct {
				Latitude  float64 `json:"latitude"`
				Longitude float64 `json:"longitude"`
			} `json:"location"`
		} `json:"geocode"`
		Verdict struct {
			AddressComplete          bool `json:"addressComplete"`
			HasUnconfirmedComponents bool `json:"hasUnconfirmedComponents"`
		} `json:"verdict"`
	} `json:"result"`
}

// ValidateAddress validates, corrects, and standardizes the given address lines,
// returning the formatted address plus the geocoded location when available.
func (c *Client) ValidateAddress(ctx context.Context, addressLines []string) (*AddressValidationResult, error) {
	reqBody := map[string]any{
		"address": map[string]any{
			"addressLines": addressLines,
		},
	}

	var raw json.RawMessage
	url := c.keyedURL(addrValBase, ":validateAddress")
	if err := c.postJSON(ctx, url, reqBody, nil, &raw); err != nil {
		return nil, err
	}

	var resp locAddrValResponse
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}

	out := &AddressValidationResult{
		FormattedAddress:       resp.Result.Address.FormattedAddress,
		AddressComplete:        resp.Result.Verdict.AddressComplete,
		HasUnconfirmedComponen: resp.Result.Verdict.HasUnconfirmedComponents,
		Raw:                    raw,
	}

	if loc := resp.Result.Geocode.Location; loc != nil {
		out.Lat = loc.Latitude
		out.Lng = loc.Longitude
		out.HasGeocode = true
	}

	return out, nil
}
