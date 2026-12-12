SHELL := /bin/bash
.DEFAULT_GOAL := test
ID ?=
V ?=
BASE ?= $(shell git rev-parse --verify '@{upstream}' 2>/dev/null || git rev-parse HEAD 2>/dev/null)
BENCHTIME ?= 100ms
COUNT ?= 3


# Optional positional arguments: make test 206 2 (or ID=206 V=2).
ifneq ($(filter test bench new,$(firstword $(MAKECMDGOALS))),)
args := $(wordlist 2,3,$(MAKECMDGOALS))
ifneq ($(word 4,$(MAKECMDGOALS)),)
$(error Too many arguments)
endif
ifneq ($(args),)
ifneq ($(filter test bench new,$(args)),)
$(error Run one command at a time)
endif
ifneq ($(ID),)
ifneq ($(ID),$(word 1,$(args)))
$(error Conflicting problem IDs)
endif
endif
override ID := $(word 1,$(args))
ifneq ($(word 2,$(args)),)
ifneq ($(V),)
ifneq ($(V),$(word 2,$(args)))
$(error Conflicting versions)
endif
endif
override V := $(word 2,$(args))
endif
.PHONY: $(args)
$(args):
	@:
endif
endif

.PHONY: test bench new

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
	count=0; failed=0; pending=0; ready_count=0; ready=(); \
	while IFS= read -r dir; do \
	  [[ -n "$$dir" && -d "$$dir" ]] || continue; \
	  if [[ ! -f "$$dir/solution1.go" || ! -f "$$dir/solution_test.go" ]]; then \
	    if [[ -n "$$id" && "$$id" != all ]]; then echo "Not prepared for versioned tests: $$dir" >&2; failed=1; fi; \
	    continue; \
	  fi; \
	  for src in "$$dir"/solution[0-9]*.go; do \
	    name=$${src##*/}; \
	    [[ "$$name" =~ ^solution[0-9]+\.go$$ ]] || continue; \
	    [[ -z "$$version" || "$$name" == "solution$$version.go" ]] || continue; \
	    count=$$((count+1)); \
	    if [[ "$${SKIP_STUBS:-0}" == 1 ]] && awk '/^func /{f=1;next} f && /^}/{f=0;next} f && NF{n++;if ($$0 ~ /^[[:space:]]*panic\("not implemented"\)[[:space:]]*$$/)p++} END{exit !(n==1 && p==1)}' "$$src"; then \
	      echo "Pending scaffold (compile only): $$src"; \
	      pending=$$((pending+1)); \
	      (cd "$$dir"; files=("$$name" solution_test.go); [[ ! -f benchmark_test.go ]] || files+=(benchmark_test.go); go test -run '^$$' "$${files[@]}") || failed=1; continue; \
	    fi; \
	    if [[ "$$mode" == test ]]; then \
	      echo "=== test: $$src ==="; \
	      if ! (cd "$$dir"; files=("$$name" solution_test.go); [[ ! -f benchmark_test.go ]] || files+=(benchmark_test.go); go test -count=1 -v "$${files[@]}"); then failed=1; continue; fi; \
	    fi; \
	    ready+=("$$src"); ready_count=$$((ready_count+1)); \
	  done; \
	done <<< "$$dirs"; \
	if [[ "$$count" == 0 && -n "$$version" ]]; then echo "No such solution version: $$version" >&2; failed=1; fi; \
	if [[ "$$failed" != 0 ]]; then echo 'Validation failed; skip all benchmarks' >&2; exit 1; fi; \
	if [[ "$$mode" == test ]]; then echo "Tests passed; $$pending pending scaffold(s) excluded"; fi; \
	if [[ "$$ready_count" -gt 0 ]]; then \
	  for src in "$${ready[@]}"; do \
	    dir=$${src%/*}; name=$${src##*/}; \
	    if [[ ! -f "$$dir/benchmark_test.go" ]]; then echo "Skip benchmark: $$src (no benchmark)"; continue; fi; \
	    echo "=== bench: $$src ==="; \
	    (cd "$$dir"; GOMAXPROCS=1 go test -run '^$$' -bench . -benchmem -cpu=1 -benchtime='$(BENCHTIME)' -count='$(COUNT)' "$$name" solution_test.go benchmark_test.go) || failed=1; \
	  done; \
	fi; \
	echo "$$mode: $$count version(s) processed ($$pending pending)"; exit "$$failed"

new:
	@set -eu; \
	id='$(ID)'; \
	[[ "$$id" =~ ^[0-9]+$$ && -z '$(V)' ]] || { echo 'Usage: make new 206 (or ID=206)' >&2; exit 2; }; \
	dirs=("$$id".*); \
	[[ $${#dirs[@]} == 1 && -d "$${dirs[0]}" ]] || { echo 'Unknown or ambiguous problem ID' >&2; exit 2; }; \
	cd "$${dirs[0]}"; \
	max=0; active=0; source=""; \
	for file in solution[0-9]*.go; do \
	  [[ "$$file" =~ ^solution([1-9][0-9]*)\.go$$ && -f "$$file" ]] || continue; \
	  n=$${BASH_REMATCH[1]}; \
	  if (( n > max )); then max=$$n; fi; \
	  if ! grep -qx '//go:build ignore' "$$file"; then active=$$((active+1)); source="$$file"; fi; \
	done; \
	[[ "$$active" == 1 && "$$source" == "solution$$max.go" && -f solution_test.go ]] || { echo 'Expected exactly one active, latest solution and shared tests' >&2; exit 2; }; \
	if grep -q '^//go:build ' "$$source"; then echo 'Unexpected build constraint' >&2; exit 2; fi; \
	dest="solution$$((max+1)).go"; \
	[[ ! -e "$$dest" ]] || { echo 'Destination exists' >&2; exit 2; }; \
	tmp=$$(mktemp .solution.XXXXXX); trap 'rm -f "$$tmp"' EXIT; \
	{ printf '//go:build ignore\n\n'; cat "$$source"; } > "$$tmp"; \
	( set -o noclobber; cat "$$source" > "$$dest" ); \
	if ! cat "$$tmp" > "$$source"; then echo 'Could not update original build tag; inspect both files' >&2; exit 1; fi; \
	echo "Created $$dest; preserved $$source with ignore build tag"
