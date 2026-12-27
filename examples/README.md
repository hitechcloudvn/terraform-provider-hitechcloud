# Examples

| Directory | Description |
| --- | --- |
| [`provider/`](provider) | Provider configuration (production token, OTE sandbox) |
| `resources/<type>/resource.tf`, `import.sh` | One example and the import command for every resource (used by the generated docs) |
| `data-sources/<type>/data-source.tf` | One example for every data source |
| [`full/ote-quickstart/`](full/ote-quickstart) | End-to-end run against the OTE sandbox (order, pay, domain) |
| [`full/dns_zone/`](full/dns_zone) | DNS zone + records |
| [`full/vm/`](full/vm) | VM, interface and firewall rule |
| [`full/ai_instance/`](full/ai_instance) | AI Factory SSH key, volume and GPU instance |
| [`full/s3_bucket/`](full/s3_bucket) | S3 bucket and sub-user |
| [`full/account/`](full/account) | Account, services and catalogue lookups |

## Running

```shell
export HITECHCLOUD_TOKEN="hbuat_..."   # personal access token
cd full/ote-quickstart                  # or any other directory
terraform init
terraform plan
```

Resources that order services, domains or certificates create **real,
billable orders** on production. Run them against the OTE sandbox first
(`ote = true` or `HITECHCLOUD_OTE=true`). Never hard-code credentials.
