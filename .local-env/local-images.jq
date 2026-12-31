$digests[0] as $local_images |

def is_local_image:
  (.image // "") | test("^ghcr\\.io/traptitech/ns-[a-z0-9-]+:main$");

def use_local_image:
  if is_local_image then
    .image |= (if $pull_policy == "Never" then sub("^ghcr.io/traptitech/"; "") else . end
               | sub(":main$"; ":" + $tag))
    | .imagePullPolicy = $pull_policy
  else
    .
  end;

def update_pod_template:
  (.spec.template.spec
    | [.containers[]?, .initContainers[]?]
    | map(select(is_local_image)
          | .image as $image
          | {key: $image, value: ($local_images[$image] // error("Missing local image " + $image))})
    | from_entries) as $used_images
  | if $used_images == {} then
      .
    else
      .spec.template.metadata.annotations["dev.neoshowcase/local-images"] = ($used_images | tojson)
      | .spec.template.spec.containers[]? |= use_local_image
      | .spec.template.spec.initContainers[]? |= use_local_image
    end;

{apiVersion: "v1", kind: "List", items: map(update_pod_template)}
