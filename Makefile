SHELL := /bin/bash
.DEFAULT_GOAL := test
ID ?=
V ?=
BASE ?= $(shell git rev-parse --verify '@{upstream}' 2>/dev/null || git rev-parse HEAD 2>/dev/null)
BENCHTIME ?= 100ms
COUNT ?= 3

.PHONY: test bench

test bench:
	@set -eu; \
	mode='$@'; id='$(ID)'; version='$(V)'; base='$(BASE)'; \
	if [[ -n "$$version" && ( -z "$$id" || "$$id" == all ) ]]; then echo 'V requires a specific ID' >&2; exit 2; fi; \
	if [[ "$$id" == all ]] || { [[ -z "$$id" ]] && ! git rev-parse --verify "$$base^{commit}" >/dev/null 2>&1; }; then \
	  dirs=$$(for d in [0-9]*.*; do [[ ! -d "$$d" ]] || printf '%s\n' "$$d"; done); \
	elif [[ -n "$$id" ]]; then \
	  dirs=$$(for d in "$$id".*; do [[ ! -d "$$d" ]] || printf '%s\n' "$$d"; done); \
	  [[ -n "$$dirs" ]] || { echo "Unknown problem ID: $$id" >&2; exit 2; }; \
	else \
	  changes=$$({ git diff --name-only "$$base" --; git ls-files --others --exclude-standard; } | sort -u); \
	  if printf '%s\n' "$$changes" | grep -Eq '^(Makefile|go\.mod|go\.sum|\.github/workflows/|data_structure/)'; then \
	    dirs=$$(for d in [0-9]*.*; do [[ ! -d "$$d" ]] || printf '%s\n' "$$d"; done); \
	  else dirs=$$(printf '%s\n' "$$changes" | awk -F/ '$$1 ~ /^[0-9]+\./ && NF > 1 {print $$1}' | sort -u); fi; \
	fi; \
	count=0; failed=0; \
	while IFS= read -r dir; do \
	  [[ -n "$$dir" && -d "$$dir" ]] || continue; \
	  if [[ ! -f "$$dir/solution1.go" || ! -f "$$dir/solution_test.go" ]]; then \
	    if [[ -n "$$id" && "$$id" != all ]]; then echo "Not prepared for versioned tests: $$dir" >&2; failed=1; fi; \
	    continue; \
	  fi; \
	  if [[ "$$mode" == bench && ! -f "$$dir/benchmark_test.go" ]]; then echo "Skip benchmark: $$dir (no benchmark)"; continue; fi; \
	  for src in "$$dir"/solution[0-9]*.go; do \
	    name=$${src##*/}; \
	    [[ "$$name" =~ ^solution[0-9]+\.go$$ ]] || continue; \
	    [[ -z "$$version" || "$$name" == "solution$$version.go" ]] || continue; \
	    count=$$((count+1)); \
	    echo "=== $$mode: $$dir/$$name ==="; \
	    if ! (cd "$$dir"; files=("$$name" solution_test.go); [[ ! -f benchmark_test.go ]] || files+=(benchmark_test.go); \
	      if [[ "$$mode" == test ]]; then go test -count=1 -v "$${files[@]}"; \
	      else GOMAXPROCS=1 go test -run '^$$' -bench . -benchmem -cpu=1 -benchtime='$(BENCHTIME)' -count='$(COUNT)' "$${files[@]}"; fi); then failed=1; fi; \
	  done; \
	done <<< "$$dirs"; \
	if [[ "$$count" == 0 && -n "$$version" ]]; then echo "No such solution version: $$version" >&2; failed=1; fi; \
	echo "$$mode: $$count version(s) processed"; exit "$$failed"
