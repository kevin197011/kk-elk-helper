# frozen_string_literal: true

# Copyright (c) 2025 kk
#
# This software is released under the MIT License.
# https://opensource.org/licenses/MIT
#
#   rake run           # rebuild + start
#   rake push          # auto commit + pull + push
#   KK_GIT_DRY_RUN=1 rake push

begin
  require 'bundler/setup'
rescue LoadError
  # kk-git installed globally
end
require 'kk/git/rake_tasks'

task default: %w[push]

desc 'Rebuild and start'
task :run do
  commit = `git rev-parse HEAD 2>/dev/null`.strip
  version = `git describe --tags --always 2>/dev/null`.strip
  commit = "unknown" if commit.empty?
  version = "dev" if version.empty?
  sh({ "GIT_COMMIT" => commit, "GIT_VERSION" => version }, "docker", "compose", "up", "-d", "--build", "--force-recreate")
end

desc 'Auto commit, pull, push'
task :push do
  Rake::Task['git:auto_commit_push'].invoke
end
