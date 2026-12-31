# Builds the release image, tagged project-admin-api:<VERSION>, which mise push-to-ecr retags for the ECR repository of
# the same name.

variable "VERSION" {
  default = "development"
}

variable "DOCKER_BUILD_TARGET" {
  default = "final"
}

variable "IMAGE_NAME" {
  default = "project-admin"
}

target "base" {
  context   = "."
  platforms = ["linux/arm64"]
  target    = DOCKER_BUILD_TARGET
}

# The API service, built from cmd/api.
target "api" {
  inherits   = ["base"]
  dockerfile = "docker/api/Dockerfile"
  tags       = ["${IMAGE_NAME}-api:${VERSION}"]
  args = {
    SERVICE_NAME = "api"
    VERSION      = "${VERSION}"
  }
}

group "default" {
  targets = ["api"]
}
