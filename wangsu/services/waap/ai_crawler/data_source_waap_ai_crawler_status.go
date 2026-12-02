package ai_crawler

import (
	"context"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	wangsuCommon "github.com/wangsu-api/terraform-provider-wangsu/wangsu/common"
	waapAiCrawler "github.com/wangsu-api/wangsu-sdk-go/wangsu/waap/ai_crawler"
	"log"
	"time"
)

func DataSourceWaapAiCrawlerStatus() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceWaapAiCrawlerStatusRead,

		Schema: map[string]*schema.Schema{
			"domain": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Domain.",
			},
			"data": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Data.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"no_use_count": {
							Type:        schema.TypeInt,
							Required:    true,
							Description: "Not Used Action Count",
						},
						"log_count": {
							Type:        schema.TypeInt,
							Required:    true,
							Description: "LOG Action Count",
						},
						"accept_count": {
							Type:        schema.TypeInt,
							Required:    true,
							Description: "Release Action Count",
						},
						"block_count": {
							Type:        schema.TypeInt,
							Required:    true,
							Description: "Deny Action Count",
						},
					},
				},
			},
		},
	}
}

func dataSourceWaapAiCrawlerStatusRead(context context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	log.Printf("data_source.wangsu_waap_ai_crawler_status.read")

	var diags diag.Diagnostics
	request := &waapAiCrawler.GetAICrawlerControlStatusOverviewRequest{}
	request.SetDomain(data.Get("domain").(string))

	var response *waapAiCrawler.GetAICrawlerControlStatusOverviewResponse
	var err error
	err = resource.RetryContext(context, time.Duration(2)*time.Minute, func() *resource.RetryError {
		_, response, err = meta.(wangsuCommon.ProviderMeta).GetAPIV3Conn().UseWaapAiCrawlerClient().GetAICrawlerControlStatusOverview(request)
		if err != nil {
			return resource.NonRetryableError(err)
		}
		return nil
	})

	if err != nil {
		diags = append(diags, diag.FromErr(err)...)
		return diags
	}
	if response == nil || response.Data == nil {
		data.SetId("")
		return nil
	}

	if err := data.Set("data", []interface{}{
		map[string]interface{}{
			"no_use_count": tea.IntValue(response.Data.NoUseCount),
			"log_count":    tea.IntValue(response.Data.LogCount),
			"accept_count": tea.IntValue(response.Data.AcceptCount),
			"block_count":  tea.IntValue(response.Data.BlockCount),
		},
	}); err != nil {
		diags = append(diags, diag.FromErr(err)...)
		return diags
	}

	data.SetId(wangsuCommon.DataResourceIdsHash([]string{data.Get("domain").(string)}))

	return diags
}
