terraform {
  required_providers {
    wangsu = {
      source = "registry.terraform.io/wangsu-api/wangsu"
    }
  }
}

provider "wangsu" {
  secret_id  = "my-secret-id"
  secret_key = "my-secret-key"
}

resource "wangsu_waap_ai_crawler" "demo" {
  domain = "www.example.com"
  enable = "ON"

  bot_action {
    bot_name = "GPTBot"
    action   = "BLOCK"
  }
}

data "wangsu_waap_ai_crawlers" "demo" {
  domain = "www.example.com"
}

data "wangsu_waap_ai_crawler_status" "demo" {
  domain = "www.example.com"
}
