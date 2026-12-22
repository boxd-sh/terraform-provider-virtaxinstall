---
page_title: "virtaxinstall_cluster_config Data Source - virtaxinstall"
subcategory: ""
description: |-
  Renders a Virtax cluster file (TOML) from the cluster file's own settings, written as HCL under the file's own names and arranged as the file arranges them. It reaches no host and no API: the file it gives is read by `virtax-install up` as a file a person wrote.
---

# virtaxinstall_cluster_config (Data Source)

Renders a Virtax cluster file (TOML) from the cluster file's own settings, written as HCL under the file's own names and arranged as the file arranges them. It reaches no host and no API: the file it gives is read by `virtax-install up` as a file a person wrote.

Version X.Y.Z of this provider knows the cluster file of Virtax X.Y.Z and of every release before it, so it renders a file for an older release too. A version of the provider is released with every release of Virtax, under the same number.

## Example Usage

```terraform
data "virtaxinstall_cluster_config" "this" {
  release = { version = "0.1.18" }

  cluster = {
    name_servers = ["10.0.0.53"]
    ranges = [
      { name = "ports", use = "ports", blocks = ["203.0.113.10/32"], only = [{ from = 10000, to = 65535 }] },
      { name = "hosts", use = "hosts", blocks = ["203.0.113.11/32"] },
    ]
    worker = {
      outside = "eth0"
      storage = {
        pools = {
          data = {
            store    = "s3"
            endpoint = "https://s3.home.arpa"
            bucket   = "virtax-pool-0123456789"
            region   = "eu-central-1"
            prefix   = "cluster/data"
            size     = "1TiB"
          }
        }
      }
    }
  }

  control = [{ name = "ctl-0", ssh = "ubuntu@192.0.2.10", at = "10.0.1.10" }]
  worker = [
    { name = "worker-0", ssh = "ubuntu@192.0.2.20", at = "10.0.1.20" },
    { name = "worker-1", ssh = "ubuntu@192.0.2.21", at = "10.0.1.21" },
  ]
  ingress = [
    { name = "ingress-0", ssh = "ubuntu@192.0.2.30", at = "10.0.1.30", addresses = ["203.0.113.10", "203.0.113.11"] },
  ]
}

# A cluster file may hold a key, so the output that hands it on is sensitive.
output "cluster" {
  value     = data.virtaxinstall_cluster_config.this.rendered
  sensitive = true
}
```

Then the installer reads the file from the stack's output:

```sh
terraform output -raw cluster | virtax-install up -
```

## Schema

### Optional

- `release` (Dynamic) Where target servers download Virtax from, and which version. An object, as the [reference](#reference) gives it.
- `cluster` (Dynamic, Sensitive) Cluster-wide settings, and what every node or every worker has alike. An object, as the [reference](#reference) gives it.
- `control` (Dynamic) The control nodes: one, three or five. A list of objects, as the [reference](#reference) gives it.
- `worker` (Dynamic, Sensitive) The worker nodes. A list of objects, as the [reference](#reference) gives it.
- `ingress` (Dynamic) The ingress nodes. A list of objects, as the [reference](#reference) gives it.

### Read-Only

- `rendered` (String, Sensitive) The cluster file as TOML, as virtax-install reads it: every setting given, under its own name, and nothing that was left out. Sensitive: a stack that hands it on as an output marks the output sensitive.

## What it refuses

When the stack is planned, it refuses, naming the setting by its place:

- a name the cluster file does not have;
- a value that is not of its setting's kind (a text, a number, true or false, a list, an object), not an address, an address and a port or a size where the setting takes one, or none of its setting's words;
- a set where a list is taken, since a set's order is Terraform's and not the stack's: give a list, or `tolist(...)`;
- a number a cluster file cannot carry: a whole number past 64 bits, signed, or an infinite one, in `config` as anywhere else;
- a table that names the settings of two of its forms, such as a pool with both `nguid` and `file`;
- a node without a name, and two nodes of one name;
- control nodes that are not one, three or five.

A setting whose value the stack knows only once it has made something is judged when it is known, and `rendered` is unknown until then. Everything else about a cluster file is the installer's to judge when it runs. No refusal quotes the value of a setting that may hold a secret.

## Reference

Every name the cluster file takes, in the file's own order. Each argument is written as HCL exactly as the file writes it in TOML: a table is an object, a list of tables a list of objects, and a table of things by name an object by name. A name not listed here is refused, as is a value that is not of its kind or not one of its words.

Terraform's own conversions hold: a number or true or false is taken where a text is, and a text that is a number, or `"true"` or `"false"`, where a number or true or false is. A number given for a size or for overcommit is rendered as a number.

### `release`

Where target servers download Virtax from, and which version. Object.

- `url` (text): The base address releases are fetched from, http:// or https://.
- `version` (text): "latest", or a release such as "0.1.17".

### `cluster`

Cluster-wide settings, and what every node or every worker has alike. Object. Sensitive as a whole.

- `addresses` (text): The overlay block machines take their addresses from, such as 10.64.0.0/10.
- `name_servers` (list of texts): The DNS servers machines' lookups are forwarded to.
- `ssh` (text): How the installer reaches every node that says no ssh of its own.
- `at` (text): The address of every node that says no at of its own.
- `listen` (IP address): The address every node that says no listen of its own binds.
- `sessions_last` (whole number, no less than 0): Seconds a console or sign-in session lasts.
- `dead_after` (whole number, no less than 0): Seconds without a heartbeat before a node is taken for dead.
- `left_behind` (whole number, no less than 0): Seconds a moved machine's outbound flows stay forwarded through its old worker.
- `move_still` (number): Seconds a moving machine is held still for the switch, such as 0.05.
- `move_still_at_most` (number): The longest, in seconds, a moving machine may be held still before the switch is called off.
- `raise_after` (whole number, no less than 0): Seconds every node must have been able to apply newer rules before they are raised.
- `usage_reports` (true or false): Whether the cluster sends its hourly usage report.
- `ranges` (list of objects): Public address ranges for ports and for hosts.
- `api` (object): The control API on a public HTTPS hostname, through ingress.
- `console` (object): The web console on a public HTTPS hostname, through ingress.
- `sign_in` (object): An OIDC sign-in provider for the console and vx login.
- `default_issuer` (text): The certificate issuer used when none is named.
- `issuers` (list of objects): TLS certificate issuers: kind "acme" or kind "ca".
- `evpn` (object): What the endpoints of the cluster's hosts in an EVPN fabric have in common.
- `host_services` (list of objects): Cluster-managed host services: containers run on workers at fixed overlay addresses.
- `guest_services` (list of objects): Guest services: hooks run inside machines.
- `telemetry` (object): OpenTelemetry OTLP export for traces, metrics and logs.
- `worker` (object): What every worker shares, said once; a worker's own setting wins.

### `cluster.ranges[*]`

Public address ranges for ports and for hosts. List of objects.

- `name` (text): The range's name.
- `use` (one of `"ports"`, `"hosts"`): "ports" or "hosts".
- `blocks` (list of texts): The range's blocks of addresses, such as 203.0.113.10/32.
- `only` (list of objects): The spans of ports a range for ports gives out.
- `answers` (one of `"through-ingress"`, `"from-worker"`): How answers leave: "through-ingress" or "from-worker".
- `largest_segment` (whole number from 0 to 65535): The largest TCP segment, in bytes, a caller may offer through the range.

### `cluster.ranges[*].only[*]`

The spans of ports a range for ports gives out. List of objects.

- `from` (whole number from 1 to 65535): The span's first port.
- `to` (whole number from 1 to 65535): The span's last port.

### `cluster.api`

The control API on a public HTTPS hostname, through ingress. Object.

- `hostname` (text): The hostname.
- `issuer` (text): The certificate issuer, by name.
- `from` (list of texts): The source blocks allowed to reach it.

### `cluster.console`

The web console on a public HTTPS hostname, through ingress. Object.

- `hostname` (text): The hostname.
- `issuer` (text): The certificate issuer, by name.
- `from` (list of texts): The source blocks allowed to reach it.

### `cluster.sign_in`

An OIDC sign-in provider for the console and vx login. Object.

- `issuer` (text): The provider's issuer address.
- `client` (text): The client id.
- `secret` (text, sensitive): The client secret.
- `console` (text): The console's address.
- `admit` (object): Who is let in.

### `cluster.sign_in.admit`

Who is let in. Object.

- `domains` (list of texts): Email domains let in.
- `emails` (list of texts): Email addresses let in.

### `cluster.issuers[*]`

TLS certificate issuers: kind "acme" or kind "ca". List of objects.

- `kind` (one of `"acme"`, `"ca"`): "acme" or "ca".
- `name` (text): The issuer's name.
- `directory` (text): An ACME issuer's directory address.
- `email` (text): An ACME issuer's account email.
- `challenges` (list, each one of `"http-01"`, `"dns-01"`): How an ACME issuer proves names: "http-01", "dns-01" or both.
- `account` (object): An ACME issuer's external account binding: key_id and key, or a file on the control nodes.
- `certificate` (text): A CA issuer's certificate, PEM.
- `key` (text, sensitive): A CA issuer's key, PEM.
- `days` (whole number from 0 to 4294967295): How many days a CA issuer's certificates last.

It is one of these, and names nothing of another:

- An ACME issuer (`kind = "acme"`): `kind`, `name`, `directory`, `email`, `challenges`, `account`
- A CA issuer (`kind = "ca"`): `kind`, `name`, `certificate`, `key`, `days`

### `cluster.issuers[*].account`

An ACME issuer's external account binding: key_id and key, or a file on the control nodes. Object.

- `key_id` (text, sensitive): The binding's key id.
- `key` (text, sensitive): The binding's key.
- `file` (text): A file on the control nodes holding key_id and key.

It is one of these, and names nothing of another:

- A binding given: `key_id`, `key`
- A binding in a file: `file`

### `cluster.evpn`

What the endpoints of the cluster's hosts in an EVPN fabric have in common. Object.

- `as` (whole number): The AS number every host has, when they all have one.
- `links` (list of texts): The cards cabled to the fabric, when every host names them alike.
- `reserved` (object): The routed networks and route targets no network of the cluster may name.

### `cluster.evpn.reserved`

The routed networks and route targets no network of the cluster may name. Object.

- `vnis` (list, each a whole number from 0 to 4294967295): Routed networks, by number.
- `targets` (list of texts): Route targets, such as 65000:18.

### `cluster.host_services[*]`

Cluster-managed host services: containers run on workers at fixed overlay addresses. List of objects.

- `name` (text): The service's name.
- `at` (text): Its overlay address.
- `image` (text): Its image.
- `command` (list of texts): Its command.
- `args` (list of texts): Its arguments.
- `config` (any value): Configuration handed to the service as given.
- `variables` (object by name, each a text or an object of `store` and `name`): Its variables by name: a text, or { store, name } of a secret.

### `cluster.host_services[*].variables.<name>`

A variable that comes from a secret. Object.

- `store` (text): The secret store's id.
- `name` (text): The secret's name in the store.

### `cluster.guest_services[*]`

Guest services: hooks run inside machines. List of objects.

- `name` (text): The service's name.
- `image` (text): Its image.
- `command` (list of texts): Its command.
- `hooks` (list, each one of `"before-capture"`, `"after-start-from-point"`, `"after-wake"`): When it runs: "before-capture", "after-start-from-point", "after-wake".
- `keeps` (text): A directory it keeps.

### `cluster.telemetry`

OpenTelemetry OTLP export for traces, metrics and logs. Object.

- `endpoint` (text): The collector's address.
- `protocol` (one of `"grpc"`, `"http"`): "grpc" or "http".
- `headers` (object of texts by name, sensitive): Headers sent with every export.
- `traces` (true or false): Whether traces are exported.
- `metrics` (true or false): Whether metrics are exported.
- `logs` (true or false): Whether logs are exported.
- `sample` (number): The trace sampling ratio, 0 to 1.
- `metrics_every` (whole number, no less than 1): Seconds between metric exports.
- `resource` (object of texts by name): Resource attributes by name.

### `cluster.worker`

What every worker shares, said once; a worker's own setting wins. Object.

- `outside` (text): The card machines' traffic to the outside leaves by.
- `overcommit` (a number no less than 1, or `"disabled"`): Memory overcommit: a number no less than 1, or "disabled".
- `put_away` (object): A host-module swap file for cold guest memory pages.
- `storage` (object): What every worker's storage shares.

### `cluster.worker.put_away`

A host-module swap file for cold guest memory pages. Object.

- `file` (text): The file, an absolute path, the worker creates and preallocates.
- `size` (size: a whole number of bytes, or one followed by B, K, KiB, M, MiB, G, GiB, T or TiB, such as `"64GiB"`): The file's size, such as 64GiB.
- `keep` (size: a whole number of bytes, or one followed by B, K, KiB, M, MiB, G, GiB, T or TiB, such as `"64GiB"`): How much memory machines hold before pages are put away, such as 100GiB.

### `cluster.worker.storage`

What every worker's storage shares. Object.

- `local` (text): The directory for write-back caching.
- `push_before_stop` (whole number, no less than 0): Seconds to keep pushing unpushed writes on shutdown.
- `target` (object): The shared NVMe-oF TCP target every worker reaches.
- `pools` (object of objects by name): The storage pools by name: each an NVMe namespace (nguid), a file (file and size), a bucket of an S3-compatible store, or a zonal bucket of Google Cloud Storage.

### `cluster.worker.storage.target`

The shared NVMe-oF TCP target every worker reaches. Object.

- `paths` (list of addresses and ports): The target's controller endpoints, address:port.
- `subsystem` (text): The target subsystem's NQN.
- `host_nqn` (text): The host NQN every worker presents.

### `cluster.worker.storage.pools.<name>`

The storage pools by name: each an NVMe namespace (nguid), a file (file and size), a bucket of an S3-compatible store, or a zonal bucket of Google Cloud Storage. Object of objects by name.

- `nguid` (text): The NVMe namespace's NGUID, 32 hex digits.
- `file` (text): A file-backed pool's file.
- `store` (one of `"s3"`, `"gcs"`): A bucket's store: "s3", an S3-compatible one (left out, the same), or "gcs", a zonal bucket of Google Cloud Storage in the workers' own zone.
- `endpoint` (text): An S3-compatible bucket's endpoint, an https:// address.
- `bucket` (text): The bucket's name.
- `region` (text): An S3-compatible bucket's region.
- `prefix` (text): The part of the bucket the pool is kept under.
- `size` (size: a whole number of bytes, or one followed by B, K, KiB, M, MiB, G, GiB, T or TiB, such as `"64GiB"`): A file's or a bucket's size, such as 64GiB or 1TiB.
- `key` (object): An S3-compatible bucket's key, where the hosts have no credentials of their own from the store.

It is one of these, and names nothing of another:

- A pool on an NVMe namespace: `nguid`, `store`
- A pool in a file: `file`, `size`, `store`
- A pool in a bucket of an S3-compatible store (`store = "s3"`): `store`, `endpoint`, `bucket`, `region`, `prefix`, `size`, `key`
- A pool in a zonal bucket of Google Cloud Storage (`store = "gcs"`): `store`, `bucket`, `prefix`, `size`

### `cluster.worker.storage.pools.<name>.key`

An S3-compatible bucket's key, where the hosts have no credentials of their own from the store. Object.

- `id` (text, sensitive): The key's id.
- `secret` (text, sensitive): The key's secret.

### `control`

The control nodes: one, three or five. List of objects.

- `name` (text): The node's name.
- `ssh` (text): The ssh target the installer reaches the host by.
- `at` (text): The address, or the name in DNS, the other nodes reach it at.
- `listen` (IP address): The address its control ports bind.
- `console_listen` (address and port, such as `192.0.2.10:7400`): The address and port of the console.
- `api_listen` (address and port, such as `192.0.2.10:7400`): An address and port the API also listens at for callers.

### `worker`

The worker nodes. List of objects. Sensitive as a whole.

- `name` (text): The node's name.
- `ssh` (text): The ssh target the installer reaches the host by.
- `at` (IPv4 address): Its IPv4 address on the network the nodes share.
- `listen` (IP address): The address its ports bind.
- `outside` (text): Its own card to the outside.
- `evpn` (object): This host's endpoint in an EVPN fabric.
- `spare` (whole number from 0 to 4294967295): VMM processes started in advance.
- `overcommit` (a number no less than 1, or `"disabled"`): Memory overcommit: a number no less than 1, or "disabled".
- `put_away` (object): A host-module swap file for cold guest memory pages.
- `longest` (whole number from 0 to 4294967295): The longest memory layer chain per region before a merge.
- `move_way` (one of `"straight"`, `"pool"`): How machines move away: "straight" or "pool".
- `move_connections` (one of `"each"`, `"shared"`): How a move's calls reach the other worker: "each" or "shared".
- `move_reader` (one of `"mapping"`, `"module"`): How a moving machine's memory is read: "mapping" or "module".
- `move_self_check` (true or false): Whether host-module move reads are checked against a mapping.
- `scratch` (text): The scratch directory for OCI image conversion.
- `vmm_assets` (text): The VMM assets cache directory.
- `stretches` (list of texts): Initial byte slices of shared namespaces, such as storage-1:0..512GiB.
- `storage` (object): Its storage.

### `worker.evpn`

This host's endpoint in an EVPN fabric. Object.

- `as` (whole number): Its AS number.
- `endpoint` (text): Its endpoint address.
- `links` (list of texts): Its cards cabled to the fabric.

### `worker.put_away`

A host-module swap file for cold guest memory pages. Object.

- `file` (text): The file, an absolute path, the worker creates and preallocates.
- `size` (size: a whole number of bytes, or one followed by B, K, KiB, M, MiB, G, GiB, T or TiB, such as `"64GiB"`): The file's size, such as 64GiB.
- `keep` (size: a whole number of bytes, or one followed by B, K, KiB, M, MiB, G, GiB, T or TiB, such as `"64GiB"`): How much memory machines hold before pages are put away, such as 100GiB.

### `worker.storage`

Its storage. Object.

- `local` (text): The directory for write-back caching.
- `chunk` (whole number, no less than 0): The storage chunk size in bytes.
- `queues` (whole number from 1 to 65535): The number of virtio-blk queues.
- `push_before_stop` (whole number, no less than 0): Seconds to keep pushing unpushed writes on shutdown.
- `target` (object): Its NVMe-oF TCP target.
- `pools` (object of objects by name): The storage pools by name: each an NVMe namespace (nguid), a file (file and size), a bucket of an S3-compatible store, or a zonal bucket of Google Cloud Storage.

### `worker.storage.target`

Its NVMe-oF TCP target. Object.

- `paths` (list of addresses and ports): The target's controller endpoints, address:port.
- `subsystem` (text): The target subsystem's NQN.
- `host_nqn` (text): The host NQN it presents.
- `host_id` (text): Its own NVMe host id, 32 hex digits.
- `connections` (whole number, no less than 1): TCP connections per controller.
- `timeout_seconds` (whole number, no less than 1): The command timeout in seconds.

### `worker.storage.pools.<name>`

The storage pools by name: each an NVMe namespace (nguid), a file (file and size), a bucket of an S3-compatible store, or a zonal bucket of Google Cloud Storage. Object of objects by name.

- `nguid` (text): The NVMe namespace's NGUID, 32 hex digits.
- `file` (text): A file-backed pool's file.
- `store` (one of `"s3"`, `"gcs"`): A bucket's store: "s3", an S3-compatible one (left out, the same), or "gcs", a zonal bucket of Google Cloud Storage in the workers' own zone.
- `endpoint` (text): An S3-compatible bucket's endpoint, an https:// address.
- `bucket` (text): The bucket's name.
- `region` (text): An S3-compatible bucket's region.
- `prefix` (text): The part of the bucket the pool is kept under.
- `size` (size: a whole number of bytes, or one followed by B, K, KiB, M, MiB, G, GiB, T or TiB, such as `"64GiB"`): A file's or a bucket's size, such as 64GiB or 1TiB.
- `key` (object): An S3-compatible bucket's key, where the hosts have no credentials of their own from the store.

It is one of these, and names nothing of another:

- A pool on an NVMe namespace: `nguid`, `store`
- A pool in a file: `file`, `size`, `store`
- A pool in a bucket of an S3-compatible store (`store = "s3"`): `store`, `endpoint`, `bucket`, `region`, `prefix`, `size`, `key`
- A pool in a zonal bucket of Google Cloud Storage (`store = "gcs"`): `store`, `bucket`, `prefix`, `size`

### `worker.storage.pools.<name>.key`

An S3-compatible bucket's key, where the hosts have no credentials of their own from the store. Object.

- `id` (text, sensitive): The key's id.
- `secret` (text, sensitive): The key's secret.

### `ingress`

The ingress nodes. List of objects.

- `name` (text): The node's name.
- `ssh` (text): The ssh target the installer reaches the host by.
- `at` (text): The address, or the name in DNS, the other nodes reach it at.
- `listen` (IP address): The address its ports bind.
- `addresses` (list of texts): The public addresses or blocks it serves.
- `dns` (object): An authoritative DNS listener.
- `edge` (list of texts): Cards to attach the edge data plane to.

### `ingress.dns`

An authoritative DNS listener. Object.

- `address` (text): One of its addresses.
- `name` (text): The public NS hostname delegated to the address.
