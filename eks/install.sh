#!/bin/sh
set -eu

# These sample Ingress resources need an existing controller compatible with
# the nginx class and its gRPC annotations. Do not install retired ingress-nginx.
if ! kubectl get ingressclass nginx >/dev/null; then
    echo 'Configure a supported ingress controller for the EKS manifests first.' >&2
    exit 1
fi
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.22.0/cert-manager.yaml
