# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-12-09

First release.

### Added
- `Code`, `Class` and `Is` read the SQLSTATE of the first error in the chain
  that has a `SQLState() string` method.
- Named predicates for integrity violations, transaction conflicts, canceled
  statements and unavailable locks.
- `Constraint` reads the constraint name from the same error as the code.
