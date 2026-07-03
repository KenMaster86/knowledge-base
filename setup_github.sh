#!/bin/sh
gh api -X PUT /repos/lizhou/knowledge-base/branches/main/protection -F "required_status_checks[strict]=true" -F "required_status_checks[contexts][]=bazel-test" -F "enforce_admins=true" -F "required_pull_request_reviews[required_approving_review_count]=1"
