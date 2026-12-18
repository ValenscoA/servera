# 0080. An S3 server in a Compose file becomes a bucket

- **Status:** Accepted
- **Date:** 2026-12-18

## Context

Many self-hosted apps keep their files in S3, and their Compose files ship an S3 server beside them:
MinIO (`minio/minio`, `quay.io/minio/minio`, `bitnami/minio`), its fork `pgsty/silo`, or RustFS
(`rustfs/rustfs`). Some also ship a `minio/mc` container that creates the bucket and exits. Plane,
Langfuse, Dify, LobeHub, Outline and Penpot are among them.

Servera already has buckets (ADR 0017): a bucket service gets, in each environment, its own Garage
bucket and a key limited to it, with an hourly encrypted off-site copy. But the Compose importer
(ADR 0038), and so the templates (ADR 0040), could only keep the file's S3 server as a plain
container. That container has no backups, its data sits on one volume, and its root credentials can
do anything on it. Issue #1 asked for a template to have a bucket. Mert Topuz worked out the shape
there, as the importer treats a database image: by the image, with the apps' variables rewritten.

## Decision

**What is recognised.** A service whose image is `minio/minio`, `quay.io/minio/minio`,
`bitnami/minio`, `pgsty/silo` or `rustfs/rustfs` (any tag) is an S3 server. It becomes a Servera
bucket when all of these hold:

- object storage is enabled on the installation;
- **Managed** is on, which is the default. Turned off, the image stays a plain container, as before;
- the services that use it name exactly **one** bucket, in variables named like a bucket
  (`AWS_S3_BUCKET_NAME`, `S3_BUCKET`, `MINIO_BUCKET`…).

Otherwise it stays a plain container, and the preview says why:
- **More than one bucket name:** a Servera bucket is one bucket, and mapping only one of them would
  break the rest.
- **No bucket name:** the app most likely creates its buckets itself, which the bucket's own key
  cannot do.

**What it becomes.** A bucket service, deployed like any other bucket. Its volumes, ports, command
and credentials are dropped, as a managed database's are; the preview shows it as a bucket. A `minio/mc` (or `quay.io/minio/mc`,
`bitnami/minio-client`) service that uses it is skipped, because Servera creates the bucket.

**What changes in the services that use it**, each rewrite shown in the preview, as for databases:

| In the file | Becomes |
|---|---|
| a URL to it (`http://minio:9000`) | `${{<bucket>.ENDPOINT}}`, the bucket's public endpoint |
| the server's root user, in a variable named like an access key | `${{<bucket>.ACCESS_KEY_ID}}` |
| its root password, in a variable named like a secret | `${{<bucket>.SECRET_ACCESS_KEY}}` |
| the bucket's name | `${{<bucket>.BUCKET}}` |
| a variable named like a region | `${{<bucket>.REGION}}`, which Garage checks in the signature |

The root user and password are those of the file (`MINIO_ROOT_USER`/`MINIO_ROOT_PASSWORD`, the
older `MINIO_ACCESS_KEY`/`MINIO_SECRET_KEY`, RustFS's `RUSTFS_ACCESS_KEY`/`RUSTFS_SECRET_KEY`), or
the image's default when the file sets none. A bare host (`MINIO_ENDPOINT=minio:9000`) cannot be
rewritten into a full URL: it is listed with the bucket's endpoint to put there.

**Browser uploads (CORS).** Apps such as Plane upload from the browser to presigned URLs, which is a
cross-origin request from the app's domain to `s3.<apps domain>`. A bucket the importer creates
carries a CORS rule in its settings:
- any origin, methods GET, HEAD, PUT, POST and DELETE, any header, `ETag` exposed;
- Servera sets the rule with the bucket's own key on every deploy of the bucket, so a new
  environment or a preview gets it too;
- the bucket's Settings show it and can turn it off.

Buckets made by hand have no such setting, and Servera leaves their CORS alone. Any origin does not
widen access: every request still needs a signature or a presigned URL, and a rule pinned to the
app's domain would go stale when a custom domain is added.

**The key is narrower than the file's.** The app gets the bucket's own key, not the server's root
credentials. It can read, write and manage that bucket. It cannot create, list or delete other
buckets, or use MinIO's admin API. An app that creates a bucket under another name at run time
fails with "access denied"; the importer keeps MinIO plain for files that name no bucket, and the
guide says how to recognise the case.

**Addressing.** Garage serves path-style URLs only (`endpoint/bucket/key`). The file's own setting
for that (`AWS_S3_FORCE_PATH_STYLE`, `S3_FORCE_PATH_STYLE`…) is kept as it is, and the guide lists
the common names. MinIO needs path style without its own domain too, so most files already set it.

## Alternatives considered

- **A marker in `x-servera` (`bucket: true`).** Explicit, but it would work only in Servera's own
  templates. Recognising the image makes every imported file that ships MinIO work too, and keeps a
  template runnable with `docker compose up`.
- **A default CORS rule on every bucket.** Simpler, but it would change buckets people made by hand
  and may have configured themselves.
- **Keeping the root credentials** by giving the bucket's key more rights. Garage keys are per bucket,
  and a key that can create buckets would reach the whole storage of the installation.

## Consequences

- Templates can ship apps that keep files in S3: their files are backed up and copied off-site like
  any bucket, and the file still runs as it is with `docker compose up`.
- Importing a Compose file that ships MinIO now creates a bucket by default instead of a MinIO
  container. Turning **Managed** off in the preview keeps the old behaviour.
- Buckets live on the control plane's disk (see Limits in the buckets guide). A template that relies
  on one says so.
- The image list and the variable patterns are heuristics, like the database ones. A file they miss
  still imports, with MinIO as a plain container.
