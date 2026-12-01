#!/bin/bash
# Shared settings for the release scripts. Source this file, do not run it.
REGISTRY_URL="https://tf-registry.internal.tarwelaan.nl"
REGISTRY_NAMESPACE="biodiscus"
PROVIDER_TYPE="omada"
PROVIDER_DESCRIPTION="Manages TP-Link Omada controller resources"
PROTOCOL_VERSION="6.0"

PROVIDER_NAME="terraform-provider-${PROVIDER_TYPE}"
PLATFORMS="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64"
