# Acceptance Testing

## Requirements

### Organization and User

You need an organization to run your tests in,
and you need access to a user with owner privileges on that repo.

#### Org Secret

You need a secret configured within that organization, visibility set to
0 selected repos.

#### Org Advanced Security Configurations

The org requires an advanced security configuration with Dependency scanning >
Dependency graph > Dependabot alerts set to disabled, and configured to apply
to all newly created repositories. This prevents non-empty plans from the
provider setting vulnerability reporting to true on repo import, then wanting to
set it to null.

#### User Token

You will need a PAT for the user with the following scopes:
 - `repo`
 - `admin:org`
 - `delete_repo`
 - `read:user`
 - `user:email`
 - `admin:public_key`
 - `admin:gpg_key`
 - `codespace`
 - `admin:repo_hook`
 - `admin:org_hook`

#### IP Allow List

The org must contain any IP allow list. A simple `0.0.0.0/0` will allow all IPs
while allowing tests to pass.

#### Member Permissions

Pages creation must be enabled under Org Settings > Member privileges > Pages creation.

### Template Repo

You need a template repository in your [organization](#organization-and-user) called `terraform-template-module`.
One can be generated from [terraformtesting/terraform](https://github.com/terraformtesting/terraform-template-module).

This repo must contain a release.

### Env Vars
 - `TF_ACC`: must be set to 1 to allow acceptance tests to run
 - `GITHUB_BASE_URL`: the API to test, https://api.github.com/ or a GHES instance
 - `GITHUB_TOKEN`: a PAT token for the user to run tests as
 - `GITHUB_ORGANIZATION`: the name of the [organization](#organization-and-user) to run the tests in
 - `GITHUB_OWNER`: same as `GITHUB_ORGANIZATION`
 - `GITHUB_TEST_USER`: a username to run tests as
 - `GITHUB_TEST_USER_EMAIL`: email for `GITHUB_TEST_USER` account
 - `GITHUB_TEST_OWNER`: used as a lookup username in certain tests
 - `GITHUB_TEST_COLLABORATOR`: a username to invite as a collaborator in tests
 - `GITHUB_TEMPLATE_REPOSITORY`: a template repo, see [Template Repo](#template-repo)
 - `GITHUB_TEMPLATE_REPOSITORY_RELEASE_ID`: the id of the release within the template repo
 - `ORG_SECRET_NAME`: the name of your [organization secret](#org-secret)
