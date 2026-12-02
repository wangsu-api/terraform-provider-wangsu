package ai_crawler

import (
	"context"
	"errors"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	wangsuCommon "github.com/wangsu-api/terraform-provider-wangsu/wangsu/common"
	waapAiCrawler "github.com/wangsu-api/wangsu-sdk-go/wangsu/waap/ai_crawler"
	"log"
	"time"
)

func ResourceWaapAiCrawler() *schema.Resource {
	return &schema.Resource{
		ReadContext:   ResourceWaapAiCrawlerRead,
		UpdateContext: ResourceWaapAiCrawlerUpdate,
		CreateContext: ResourceWaapAiCrawlerCreate,
		DeleteContext: ResourceWaapAiCrawlerDelete,

		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},

		Schema: map[string]*schema.Schema{
			"domain": {
				Type:        schema.TypeString,
				Required:    true,
				Description: "Domain.",
			},
			"enable": {
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
				Description: "Switch state.<br/>ON: Enable<br/>OFF: Disable",
			},
			"bot_action": {
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				Description: "AI crawler action configuration.",
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"bot_name": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Bot name.",
						},
						"action": {
							Type:        schema.TypeString,
							Required:    true,
							Description: "Action.<br/>NO_USE: Not Used.<br/>LOG: Log.<br/>BLOCK: Deny.<br/>ACCEPT: Release.",
						},
					},
				},
			},
		},
	}
}

func ResourceWaapAiCrawlerRead(context context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	log.Printf("resource.waap_ai_crawler.read")
	var diags diag.Diagnostics

	if data.Id() != "" {
		_ = data.Set("domain", data.Id())
	} else if domain, ok := data.GetOk("domain"); ok {
		data.SetId(domain.(string))
	}

	// 读总开关
	switchRequest := &waapAiCrawler.GetAICrawlerSwitchRequest{}
	switchRequest.SetDomain(data.Id())
	var switchResponse *waapAiCrawler.GetAICrawlerSwitchResponse
	var err error
	err = resource.RetryContext(context, time.Duration(2)*time.Minute, func() *resource.RetryError {
		_, switchResponse, err = meta.(wangsuCommon.ProviderMeta).GetAPIV3Conn().UseWaapAiCrawlerClient().GetAICrawlerSwitch(switchRequest)
		if err != nil {
			return resource.NonRetryableError(err)
		}
		return nil
	})
	if err != nil {
		diags = append(diags, diag.FromErr(err)...)
		return diags
	}
	if switchResponse != nil && switchResponse.Data != nil {
		_ = data.Set("enable", tea.StringValue(switchResponse.Data.Enable))
	}

	// 读爬虫动作列表
	listRequest := &waapAiCrawler.QueryAICrawlerListRequest{}
	listRequest.SetDomain(data.Id())
	var listResponse *waapAiCrawler.QueryAICrawlerListResponse
	err = resource.RetryContext(context, time.Duration(2)*time.Minute, func() *resource.RetryError {
		_, listResponse, err = meta.(wangsuCommon.ProviderMeta).GetAPIV3Conn().UseWaapAiCrawlerClient().QueryAICrawlerList(listRequest)
		if err != nil {
			return resource.NonRetryableError(err)
		}
		return nil
	})
	if err != nil {
		diags = append(diags, diag.FromErr(err)...)
		return diags
	}
	if listResponse != nil && listResponse.Data != nil {
		botAction := make([]interface{}, len(listResponse.Data))
		for i, bot := range listResponse.Data {
			botAction[i] = map[string]interface{}{
				"bot_name": tea.StringValue(bot.BotName),
				"action":   tea.StringValue(bot.Action),
			}
		}
		_ = data.Set("bot_action", botAction)
	}

	return diags
}

func ResourceWaapAiCrawlerUpdate(context context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	log.Printf("resource.waap_ai_crawler.update")
	var diags diag.Diagnostics

	if data.HasChange("domain") {
		oldDomain, _ := data.GetChange("domain")
		_ = data.Set("domain", oldDomain)
		diags = append(diags, diag.FromErr(errors.New("Domain cannot be changed."))...)
		return diags
	}

	// 总开关变化
	if data.HasChange("enable") {
		request := &waapAiCrawler.SetAICrawlerSwitchRequest{}
		request.SetDomain(data.Id())
		request.SetEnable(data.Get("enable").(string))
		var err error
		err = resource.RetryContext(context, time.Duration(2)*time.Minute, func() *resource.RetryError {
			_, _, err = meta.(wangsuCommon.ProviderMeta).GetAPIV3Conn().UseWaapAiCrawlerClient().SetAICrawlerSwitch(request)
			if err != nil {
				return resource.NonRetryableError(err)
			}
			return nil
		})
		if err != nil {
			diags = append(diags, diag.FromErr(err)...)
			return diags
		}
	}

	// 爬虫动作变化：单个爬虫用 SetAction，多个爬虫用 BatchSetAction
	if data.HasChange("bot_action") {
		actionGroups := map[string][]string{}
		if v, ok := data.GetOk("bot_action"); ok {
			for _, item := range v.([]interface{}) {
				botMap := item.(map[string]interface{})
				botName := botMap["bot_name"].(string)
				action := botMap["action"].(string)
				actionGroups[action] = append(actionGroups[action], botName)
			}
		}
		var err error
		for action, botNames := range actionGroups {
			if len(botNames) == 1 {
				request := &waapAiCrawler.SetAiCrawlerActionRequest{}
				request.SetDomain(data.Id())
				request.SetBotName(botNames[0])
				request.SetAction(action)
				err = resource.RetryContext(context, time.Duration(2)*time.Minute, func() *resource.RetryError {
					_, _, err = meta.(wangsuCommon.ProviderMeta).GetAPIV3Conn().UseWaapAiCrawlerClient().SetAiCrawlerAction(request)
					if err != nil {
						return resource.NonRetryableError(err)
					}
					return nil
				})
			} else {
				botNameList := make([]*string, len(botNames))
				for i, name := range botNames {
					botNameList[i] = tea.String(name)
				}
				request := &waapAiCrawler.BatchSetAICrawlerActionRequest{}
				request.SetDomain(data.Id())
				request.SetAction(action)
				request.SetBotNameList(botNameList)
				err = resource.RetryContext(context, time.Duration(2)*time.Minute, func() *resource.RetryError {
					_, _, err = meta.(wangsuCommon.ProviderMeta).GetAPIV3Conn().UseWaapAiCrawlerClient().BatchSetAICrawlerAction(request)
					if err != nil {
						return resource.NonRetryableError(err)
					}
					return nil
				})
			}
			if err != nil {
				diags = append(diags, diag.FromErr(err)...)
				return diags
			}
		}
	}

	return diags
}

func ResourceWaapAiCrawlerCreate(context context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	log.Printf("resource.waap_ai_crawler.create")
	var diags diag.Diagnostics
	err := errors.New("please execute \"terraform import <resource>.<resource_name> <domain>\" before executing \"terraform apply\" for the first time")
	diags = append(diags, diag.FromErr(err)...)
	return diags
}

func ResourceWaapAiCrawlerDelete(context context.Context, data *schema.ResourceData, meta interface{}) diag.Diagnostics {
	log.Printf("resource.waap_ai_crawler.delete")
	data.SetId("")
	return nil
}
