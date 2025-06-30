# Contributing

## How-to guides

### Build the Container image

```shell
sudo snap install rockcraft --classic --stable
rockcraft pack -v
sudo rockcraft.skopeo --insecure-policy copy oci-archive:myapp_0.0.1_amd64.rock docker-daemon:myapp:latest
docker run myapp:latest
```
