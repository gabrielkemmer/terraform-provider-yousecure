# Terraform Provider for Host You Secure (`yousecure/yousecure`)

Provider oficial em Go (Terraform Plugin Framework v1) para gerenciar sua infraestrutura na Host You Secure como código (IaC).

Documentação completa: https://yousecure.io/docs/terraform

## Recursos Suportados

- `yousecure_firewall_rule`: Regras do Cloud Firewall de borda
- `yousecure_database`: Bancos de Dados Gerenciados (PostgreSQL, MySQL, Redis, MongoDB) com TLS e backup diário
- `yousecure_vpc`: Redes Privadas criptografadas (WireGuard Mesh)
- `yousecure_s3_iam_key`: Sub-chaves IAM S3 com escopo restrito (`write_only`, `read_only`, `read_write`)

## Autenticação

Gere um token `ysk_cloud_...` em https://yousecure.io/dashboard (aba **API & CLI**) e exporte:

```bash
export YOUSECURES_TOKEN="ysk_cloud_..."
```

## Build Local & Publicação

```bash
go mod tidy
go build -o terraform-provider-yousecure .
```

Para publicar no Terraform Registry, crie um repositório público `github.com/yousecure/terraform-provider-yousecure`, configure a chave GPG no GitHub Actions e publique uma tag `v0.1.0` usando `.goreleaser.yml`.
