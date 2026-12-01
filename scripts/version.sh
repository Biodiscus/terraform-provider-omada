#!/bin/bash
set -euo pipefail
echo "0.1.$(git rev-list --count HEAD)"
