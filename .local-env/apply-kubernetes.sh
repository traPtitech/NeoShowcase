#!/usr/bin/env bash
set -euo pipefail

kube=("$1" --context "$2")
overlay=$3
image_versions=$4
image_tag=$5
pull_policy=$6

manifests=$(mktemp)
trap 'rm -f -- "$manifests"' EXIT
kustomize build --enable-helm --load-restrictor LoadRestrictionsNone "$overlay" |
  yq -o=json |
  jq -s --slurpfile digests "$image_versions" --arg tag "$image_tag" \
    --arg pull_policy "$pull_policy" -f local-images.jq > "$manifests"

"${kube[@]}" apply -f base/namespaces.yaml
migrate=("${kube[@]}" -n ns-system)
previous_job=$("${migrate[@]}" get job ns-migrate --ignore-not-found \
  -o 'jsonpath={.metadata.uid}{" "}{.status.conditions[?(@.status=="True")].type}')
if [ -n "$previous_job" ]; then
  read -r job_uid conditions <<< "$previous_job"
  case " $conditions " in
    *" Complete "*|*" Failed "*) ;;
    *) echo "ns-migrate is already running. Wait for it to finish before applying again." >&2; exit 1 ;;
  esac
  # Only expire the Job we inspected, even if another apply replaced it.
  "${migrate[@]}" patch job ns-migrate --type=json \
    -p "[{\"op\":\"test\",\"path\":\"/metadata/uid\",\"value\":\"$job_uid\"},{\"op\":\"add\",\"path\":\"/spec/ttlSecondsAfterFinished\",\"value\":0}]"
  "${migrate[@]}" wait --for=delete job/ns-migrate --timeout=60s
fi

kustomize build crd | "${kube[@]}" apply -f -
apply_phase() {
  jq --arg phase "$1" '
    def application: .metadata.namespace == "ns-system" and (.kind == "Deployment" or .kind == "StatefulSet");
    def migration: .metadata.namespace == "ns-system" and .kind == "Job" and .metadata.name == "ns-migrate";
    .items |= map(select(if $phase == "prerequisites" then (application or migration | not) else application end))
  ' "$manifests" | "${kube[@]}" apply -f -
}

# Keep the previous application revisions in place until the schema is ready.
apply_phase prerequisites
jq '.items[] | select(.metadata.namespace == "ns-system" and .kind == "Job" and .metadata.name == "ns-migrate")' \
  "$manifests" | "${migrate[@]}" create -f -

deadline=$((SECONDS + 910))
while :; do
  conditions=$("${migrate[@]}" get job ns-migrate --request-timeout=10s \
    -o 'jsonpath={.status.conditions[?(@.status=="True")].type}')
  case " $conditions " in
    *" Complete "*) break ;;
    *" Failed "*|*" FailureTarget "*)
      echo "ns-migrate failed." >&2
      "${migrate[@]}" logs job/ns-migrate --all-containers --tail=60 >&2 || true
      exit 1 ;;
  esac
  if [ "$SECONDS" -ge "$deadline" ]; then
    echo "Timed out waiting for ns-migrate." >&2
    exit 1
  fi
  sleep 2
done

apply_phase application
