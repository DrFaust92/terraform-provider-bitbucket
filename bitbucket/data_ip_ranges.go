package bitbucket

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

type PaginatedIPRanges struct {
	Items     []IPRange `json:"items,omitempty"`
	SyncToken int       `json:"syncToken,omitempty"`
}

type IPRange struct {
	Network    string   `json:"network"`
	MaskLen    int      `json:"mask_len"`
	CIDR       string   `json:"cidr"`
	Mask       string   `json:"mask"`
	Regions    []string `json:"region"`
	Products   []string `json:"product"`
	Directions []string `json:"direction"`
	Perimeter  string   `json:"perimeter"`
}

func dataIPRanges() *schema.Resource {
	return &schema.Resource{
		ReadWithoutTimeout: dataReadIPRanges,

		Schema: map[string]*schema.Schema{
			"ranges": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"network": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"mask_len": {
							Type:     schema.TypeInt,
							Computed: true,
						},
						"cidr": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"mask": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"regions": {
							Type:     schema.TypeSet,
							Elem:     &schema.Schema{Type: schema.TypeString},
							Computed: true,
						},
						"products": {
							Type:     schema.TypeSet,
							Elem:     &schema.Schema{Type: schema.TypeString},
							Computed: true,
						},
						"directions": {
							Type:     schema.TypeSet,
							Elem:     &schema.Schema{Type: schema.TypeString},
							Computed: true,
						},
						"perimeter": {
							Type:     schema.TypeString,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataReadIPRanges(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {

	req, err := http.Get("https://ip-ranges.atlassian.com/")
	if err != nil {
		return diag.FromErr(err)
	}

	if req.StatusCode == http.StatusNotFound {
		return diag.Errorf("IP whitelist not found")
	}

	var pageIpRanges PaginatedIPRanges
	if err := decodeJSON(req, &pageIpRanges); err != nil {
		return diag.FromErr(err)
	}

	log.Printf("[DEBUG] IP Ranges Decoded: %#v", pageIpRanges)

	d.SetId(fmt.Sprintf("%d", pageIpRanges.SyncToken))
	d.Set("ranges", flattenIPRanges(pageIpRanges.Items))

	return nil
}

func flattenIPRanges(ranges []IPRange) []interface{} {
	if len(ranges) == 0 {
		return nil
	}

	var tfList []interface{}

	for _, btRaw := range ranges {
		log.Printf("[DEBUG] IP Range Response Decoded: %#v", btRaw)

		ipRange := map[string]interface{}{
			"cidr":       btRaw.CIDR,
			"mask":       btRaw.Mask,
			"mask_len":   btRaw.MaskLen,
			"network":    btRaw.Network,
			"directions": btRaw.Directions,
			"products":   btRaw.Products,
			"regions":    btRaw.Regions,
			"perimeter":  btRaw.Perimeter,
		}

		tfList = append(tfList, ipRange)
	}

	return tfList
}
