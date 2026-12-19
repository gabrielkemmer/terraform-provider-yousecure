terraform {
  required_providers {
    yousecure = {
      source  = "gabrielkemmer/yousecure"
      version = "~> 0.1.0"
    }
  }
}

provider "yousecure" {
  # Configure via env var YOUSECURES_TOKEN=ysk_cloud_...
}

resource "yousecure_vpc" "prod_mesh" {
  name = "vpc-producao"
}

resource "yousecure_firewall_rule" "allow_https" {
  proto       = "tcp"
  port        = "443"
  source_cidr = "0.0.0.0/0"
  action      = "ALLOW"
  comment     = "HTTPS publico"
}

resource "yousecure_database" "postgres_prod" {
  name   = "app_prod"
  engine = "postgresql"
  plan   = "starter"
}

resource "yousecure_s3_iam_key" "backup_agent" {
  label = "sqlserver-backup-diario"
  role  = "write_only"
}

output "vpc_cidr" {
  value = yousecure_vpc.prod_mesh.cidr
}

output "db_connection_uri" {
  value     = yousecure_database.postgres_prod.connection_uri
  sensitive = true
}
