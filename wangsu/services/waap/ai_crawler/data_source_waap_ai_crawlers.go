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

func DataSourceWaapAiCrawlers() *schema.Resource {
	return &schema.Resource{
		ReadContext: dataSourceWaapAiCrawlersRead,

		Schema: map[string]*schema.Schema{
			"domain": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "The domain for which AI crawler control configurations are queried.",
			},
			"action_list": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Action filter list.<br/>NO_USE: Not Used.<br/>LOG: Log.<br/>BLOCK: Deny.<br/>ACCEPT: Release.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"bot_category_list": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Bot category filter list.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"bot_name_list": {
				Type:        schema.TypeList,
				Optional:    true,
				Description: "Bot name filter list.",
				Elem: &schema.Schema{
					Type: schema.TypeString,
				},
			},
			"data": {
				Type:        schema.TypeList,
				Computed:    true,
				Description: "Data.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"id": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Record ID",
						},
						"bot_name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Bot name",
						},
						"bot_category": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Bot category",
						},
						"action": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Current action.<br/>NO_USE: Not Used.<br/>LOG: Log.<br/>BLOCK: Deny.<br/>ACCEPT: Release.",
						},
					},
				},
			},
		},
	}
}

func dataSourceWaapAiCrawlersRead(context context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	log.Printf("data_source.wangsu_waap_ai_crawlers.read")

	var diags diag.Diagnostics
	request := &waapAiCrawler.QueryAICrawlerListRequest{}

	request.SetDomain(data.Get("domain").(string))

	if v, ok := data.GetOk("action_list"); ok {
		actionList := v.([]interface{})
		actions := make([]*string, len(actionList))
		for i, item := range actionList {
			actions[i] = tea.String(item.(string))
		}
		request.SetActionList(actions)
	}
	if v, ok := data.GetOk("bot_category_list"); ok {
		categoryList := v.([]interface{})
		categories := make([]*string, len(categoryList))
		for i, item := range categoryList {
			categories[i] = tea.String(item.(string))
		}
		request.SetBotCategoryList(categories)
	}
	if v, ok := data.GetOk("bot_name_list"); ok {
		nameList := v.([]interface{})
		names := make([]*string, len(nameList))
		for i, item := range nameList {
			names[i] = tea.String(item.(string))
		}
		request.SetBotNameList(names)
	}

	var response *waapAiCrawler.QueryAICrawlerListResponse
	var err error
	err = resource.RetryContext(context, time.Duration(2)*time.Minute, func() *resource.RetryError {
		_, response, err = meta.(wangsuCommon.ProviderMeta).GetAPIV3Conn().UseWaapAiCrawlerClient().QueryAICrawlerList(request)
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

	result := make([]interface{}, len(response.Data))
	for i, bot := range response.Data {
		result[i] = map[string]interface{}{
			"id":           tea.StringValue(bot.Id),
			"bot_name":     tea.StringValue(bot.BotName),
			"bot_category": tea.StringValue(bot.BotCategory),
			"action":       tea.StringValue(bot.Action),
		}
	}
	if err := data.Set("data", result); err != nil {
		diags = append(diags, diag.FromErr(err)...)
		return diags
	}

	data.SetId(wangsuCommon.DataResourceIdsHash([]string{data.Get("domain").(string)}))

	return diags
}
