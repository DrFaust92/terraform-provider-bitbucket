package bitbucket

import (
	"context"
	"fmt"
	"log"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataGroups() *schema.Resource {
	return &schema.Resource{
		ReadWithoutTimeout: dataReadGroups,

		Schema: map[string]*schema.Schema{
			"workspace": {
				Type:     schema.TypeString,
				Required: true,
			},
			"groups": {
				Type:     schema.TypeSet,
				Computed: true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"name": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"slug": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"auto_add": {
							Type:     schema.TypeBool,
							Computed: true,
						},
						"permission": {
							Type:     schema.TypeString,
							Computed: true,
						},
						"email_forwarding_disabled": {
							Type:     schema.TypeBool,
							Computed: true,
						},
					},
				},
			},
		},
	}
}

func dataReadGroups(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(Clients).httpClient

	workspace := d.Get("workspace").(string)

	wsSlug, wsErr := groupsWorkspace(client, workspace)
	if wsErr != nil {
		return diag.FromErr(wsErr)
	}
	groupsReq, err := client.Get(fmt.Sprintf("1.0/groups/%s", wsSlug))

	if err != nil {
		return diag.FromErr(err)
	}

	if groupsReq.Body == nil {
		return diag.Errorf("error reading Groups (%s): empty response", d.Id())
	}

	var grps []*UserGroup

	if err := decodeJSON(groupsReq, &grps); err != nil {
		return diag.FromErr(err)
	}

	log.Printf("[DEBUG] Groups Response Decoded: %#v", grps)

	d.SetId(workspace)
	d.Set("groups", flattenUserGroups(grps))

	return nil
}

func flattenUserGroups(groups []*UserGroup) []interface{} {
	if len(groups) == 0 {
		return nil
	}

	var tfList []interface{}

	for _, btRaw := range groups {
		log.Printf("[DEBUG] User Group Response Decoded: %#v", btRaw)

		if btRaw == nil {
			continue
		}

		group := map[string]interface{}{
			"name":                      btRaw.Name,
			"permission":                btRaw.Permission,
			"slug":                      btRaw.Slug,
			"auto_add":                  btRaw.AutoAdd,
			"email_forwarding_disabled": btRaw.EmailForwardingDisabled,
		}

		tfList = append(tfList, group)
	}

	return tfList
}
