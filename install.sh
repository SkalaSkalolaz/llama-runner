#!/bin/sh
# llama-runner installer.
# POSIX sh, no bashisms. Does not require Go on the target machine.
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/SkalaSkalolaz/llama-runner/master/install.sh | sh
#   curl -fsSL .../install.sh | sh -s -- --version vX.Y.Z --with-agents
#
# See --help for all options.

set -eu

REPO="SkalaSkalolaz/llama-runner"
BIN_NAME="llama-runner"

# ---- defaults (overridable via env or flags) ----
VERSION="${LLAMA_RUNNER_VERSION:-latest}"
DEST_DIR="${LLAMA_RUNNER_BIN_DIR:-$HOME/.local/bin}"
MODEL_DIR="${LLAMA_RUNNER_MODEL_DIR:-$HOME/GGUF}"
CACHE_DIR="${LLAMA_RUNNER_CACHE_DIR:-$HOME/.cache/llama-runner}"
CONFIG_DIR="$HOME/.config/llama-runner"
AGENTS_DIR="$HOME/.config/agents"

# tri-state: "" = ask (TTY) / no (non-TTY), "yes", "no"
WANT_AGENTS=""
WANT_CHAT_TEMPLATE="yes"
WANT_CONFIG="yes"
WANT_DEFAULT_MODEL=""
DOWNLOAD_MODEL_URL=""
ALLOW_UNVERIFIED_HASH=0
ASSUME_YES=0

# Embedded SHA-256 for released versions. Updated by
# scripts/update-embedded-hashes.py on every release; do not edit by hand.
# Format: VERSION<TAB>OS<TAB>ARCH<TAB>SHA256
EMBEDDED_HASHES='
v1.15.2	windows	amd64	893efc20cd5a3f7a96cd8e3074f27a148ff2e531a3e8b083a8dedc7657bc6509
v1.15.2	linux	arm64	f8d188d7733e49db084539036a3237c25dca52d0a51d1d19cc4795a15bacb49e
v1.15.2	linux	amd64	0c7315365377343dc80c4014485b07409ca32436c7a0255536e4cee7e39dafe0
v1.15.2	darwin	arm64	4fca50f7da70348c70c2c0d8e2a19c4b7e05e651aec3ff225eda5d6a58abc918
v1.15.2	darwin	amd64	dce6f4e53677d120e9bfe85edd9faa06f1024882b456934b059e2afbc3ba19fa
v1.15.1	windows	amd64	84fecc0fe3369a685d756610f25505567884372274292a75783a02fb8573922d
v1.15.1	linux	arm64	2464f6d702fcb20052d309d73cadb572e228fa2d1d4a87356913668708861f66
v1.15.1	linux	amd64	5310398d4e652c727998994049a24b4a17943d12df3f457aa19f4e893367ba6e
v1.15.1	darwin	arm64	fda66bae2798b868245dde44154155ee1b683616680b6b67e85e582366b5c625
v1.15.1	darwin	amd64	1479f481ca2ecbf5538bd0d0ce19de1a4855a6e1ec8d3c2ad3955bccffc7de72
v1.15.0	windows	amd64	54f6987a49702af02797f0c669c1bc688ef8b0470ab34e6c923182e46aad0625
v1.15.0	linux	arm64	3e9b5b2103bff7c37ef45ff127c06dd66e475eaef6bdf7f36cde6eb26a3dd2cb
v1.15.0	linux	amd64	d2c3ec0b0e0a8e5b057ded6951fb808e5b92db2efb9d8198a34a2eb410129530
v1.15.0	darwin	arm64	f85a6c5c9c0844a68c1ef6b0e89f7da576c24b7c1710bb397a206447439e0c49
v1.15.0	darwin	amd64	477f7d89a6f5db75134949065b2124f8d14a7921e901df10be8a53e79f04f3e8
v1.14.2	windows	amd64	3ad18f8598b8ea2fdf9554e72eece59680586ef70830ab39a544e18e353a751c
v1.14.2	linux	arm64	6e5e85f8c331ad81f2d39601c70fdbc48d7e5560997c453ae2a3e6de9dc1e6e1
v1.14.2	linux	amd64	c2cb62ca2cf76b85f0e858afba1b751fd0881ed8bfd882b77838a3d6c927c594
v1.14.2	darwin	arm64	64647a162c8e8e9eab049e39fea258f7251be005261e4bdc45a9c5f90ec0344d
v1.14.2	darwin	amd64	fabda0b6e95636af61e80e568d220e62293c2bda17b057a3985f74067393acdc
v1.14.1	windows	amd64	85e4ba4a0e4bccaa97daafc2922b1619bec99559041f2bf38a162f3e6833039f
v1.14.1	linux	arm64	54707389f77ad1b13133aa51c331f75bab9c9175837820c6f40ad19da22a1653
v1.14.1	linux	amd64	9b7de955ac82507d218e0bcfd20ecfb7a85bec04aef86abf7cfea0cf687ff309
v1.14.1	darwin	arm64	72705c870ea86c049de36c208138f072c2a7645668cd5d1b80faafbb5d9b33cc
v1.14.1	darwin	amd64	59f082fea19987943d833b76fb722ef64f5f83905ca5411fc4f1b96d2bcfed6a
v1.14.0	windows	amd64	e1fd8fb8e6a3223df8e591fad59a2361f8f7022bb240c6b675a6d4ad40196cd1
v1.14.0	linux	arm64	98aa5f43e12b78b5a0d2477ee97cb67aca750020220f61ba2dbae4e9e5c16293
v1.14.0	linux	amd64	076831034fd677ff1c70241f7c3f7cebdcc20cecc67f9814fbdeec3c37a6788b
v1.14.0	darwin	arm64	228f7f97529ce13963394382845a9985fec4065edb233bc8d218dba3877c5f02
v1.14.0	darwin	amd64	06d99e03e04a36ed7c1ce7296d72faab7f04209fa6071e1c13ab84d7d976615c
v1.13.0	windows	amd64	3fdd2cd5fa8b523cd6e8c7541a203bdfec37d17109fa602b2964ef8a6d4cf1f8
v1.13.0	linux	arm64	bb95a84689a94efcfaa7a87859abf4505316848918ecf240cf0db3026ab7a04e
v1.13.0	linux	amd64	7a8ea19fe5a51285caf43e11502b607e56abac7e78529f684b0081dbce4ccabd
v1.13.0	darwin	arm64	aa49f321c1835a16de993d3ef328d052f6ecf348e16963439e571add984c2549
v1.13.0	darwin	amd64	5cc52e99bff912abfa7a66d7930309996798018fb2899a12734b21a332e69602
v1.12.0	windows	amd64	89f628be2d4aacbbd579aa25c81507c04af347febae353bb1387ad5c6f842c18
v1.12.0	linux	arm64	934ec88cc117156f52dec4d06b42d59c8b0149243bce0ebfd041db160745110b
v1.12.0	linux	amd64	38be491fc955d364f209d9b910a4f6327c868ff0b84c719a0aea698b30f097b2
v1.12.0	darwin	arm64	961fa5811c18e5e3b62834dcfde09d44b9ba0262a7dddd8671a6a3884ea0fd10
v1.12.0	darwin	amd64	4fb835aa3d7728d96149f16863f210620f08ae60548260e1b98b194cf9a137dd
v1.11.5	windows	amd64	618e0273c7f62bad9e8f48f612ec5fc5aeb2a00857880578116ecf6ef1a80183
v1.11.5	linux	arm64	697b4477c2270aac2576462e5a97a2031922e842d7e0db35cccd418a3df956f0
v1.11.5	linux	amd64	3c57b25e8572f7514b71a62411c3d08456c7dcaec623d81eb7f751aaa2912479
v1.11.5	darwin	arm64	6c02859fab8756c3e674e2dd1c7aa50951fe7d31c247fad4cd8b4d65f11a6db4
v1.11.5	darwin	amd64	b7ecf175f25da31810a78bd87d668d9300d4cff6786531e7891dca2f3c8523a7
v1.11.4	windows	amd64	77db8fb49c500b2dd092e945064d12d8b6511519d9566b8ba38310d82f6a5e2d
v1.11.4	linux	arm64	c5406dcd777ba0ac61ab3f28659dbb34a099d93576cb24ad6d034a5c4109cadf
v1.11.4	linux	amd64	6c0df9c57923d55f7f4ce84bf44d51a4d0c648d30cde0e89a041e53389213887
v1.11.4	darwin	arm64	6b73d90a0f8cdb87e4c72ac64f8e496c6a28eb3b87c8a871f78a733782d0736c
v1.11.4	darwin	amd64	66b4b80a678eb3efa6c307cb579d21f7b011490ce723d6968d6f50ee017ff420
v1.11.3	windows	amd64	70da0fad9e38f70a45ea7d861f4d40d4dc92a626edda132042df186f95d88d50
v1.11.3	linux	arm64	26ef83680e9fb39d75933b1a7881d8b74a1ad6a38e4a05951810daaa4e168cb4
v1.11.3	linux	amd64	1b28da43d54ca2cdf885f44b7510a0071ba4b075d642ea4bbde63e2e2861b00c
v1.11.3	darwin	arm64	6561416e72f3b506350c2d1e2b1f0bf95e25b2509608a1dea874ea214521f7f6
v1.11.3	darwin	amd64	eb2b18a9df3524afa0820665dcf7fed59808ea38680ac11e6e73a3e4eecda3b4
v1.11.2	windows	amd64	26bfbb3c99abc300ca7e37579d061fa07d0257cfceace6661b6cfc141869165a
v1.11.2	linux	arm64	8d76f214814a8158a7baaa3d0482c02eb8ecb63e70c271a5bd0ec0aa92be8d29
v1.11.2	linux	amd64	a206c823d1edca0955c3777f2d89fcd271b92968a19fdff3ca90f17d32964cce
v1.11.2	darwin	arm64	28aff4bb94671600b1724b12f3df6edcda62965cac250e8e5e689664a15ef3ff
v1.11.2	darwin	amd64	e96c778dab345da30b301f6911bb5d9b175a8610671d6e02d5b7ab99d2c1db3e
v1.11.1	windows	amd64	36f8a9ffe841be110ae5b4a35b8ea22a3f2f84adbce9706bf36f5b418d8f5e3b
v1.11.1	linux	arm64	b229e61e4dadd8af0e5766da4f48f4101505349ac05186a9895b07f1d1383b35
v1.11.1	linux	amd64	65e57dfc38c08b127172b03024232248abc0e633ab03585962b62ddc12941fc4
v1.11.1	darwin	arm64	40877245c08577e71f9801f8646835be1c00bb577d78b8c9d2e2c394a5162093
v1.11.1	darwin	amd64	0f7ea4ddca33b5ccd2dc9f6b53799905f061ddae48b0d8d72a59bd23034710cd
v1.11.0	windows	amd64	0933345cd8e73418411b1b77d72444a03063eb2ed93d8a90b2561c1d26ee0671
v1.11.0	linux	arm64	1a43885d08eed9893c0ef61c0300ae9fcb367540767a4038c3ac76779de60858
v1.11.0	linux	amd64	63e1ba14ced3bb82daa3d5179cec0ab2a9d52a24ee8d4309f5419e0ea37c5315
v1.11.0	darwin	arm64	ca6554e2b242c1c6dcbf7e25baa9b7e3550a3633a2646f8265ecabf6309d2b8f
v1.11.0	darwin	amd64	0296402c2f4c26077cd158fa63e11308e54009fefc815881f54f78e70d3184b7
v1.10.1	windows	amd64	f20c5319a547617d6a54b0a34052fc9c1349eae53200f1962cc79d5d732759e1
v1.10.1	linux	arm64	674628025dec79d4746763c435aec9f30da3d9c4a24a7454fd8a3df3c03ce8f7
v1.10.1	linux	amd64	c3620d514e8ff76342865d280f87dd2b2c9719bc506f743791e001e2fe20c007
v1.10.1	darwin	arm64	05cbf1888f43db77cd60ff43ac756b0b8920d0170bf3c009e4ded9e5efc183c0
v1.10.1	darwin	amd64	0d58ed6aab5a9ae1e5b03f3b46e816f85f50f377b00d3fa79d21d99f35b5a7c5
v1.10.0	windows	amd64	7c69f428fccf6c4339890d3a9c330c47511ac67c0ca44f372a8196d9c69e0312
v1.10.0	linux	arm64	f2944124bf2084cc4dc28bf406d2f61f2f4c318a9510efc49327e7b92616a2b0
v1.10.0	linux	amd64	badea417471117168a60d5050bd0e9e87b28b000d61a98167fdaf41f7dbe3778
v1.10.0	darwin	arm64	88b6162958e21fe17c57da5d6861f6f006cba38d2402ff942a9718f50475e7e0
v1.10.0	darwin	amd64	85d978fbe7b0b595d52f4a27644d0976beba9f5c2720f7461fd949a4927652dc
v1.9.0	windows	amd64	e11b52a3ba88711ad6b2b4b759aa6e98772b2bb6cb6b8c056517be3bd66b232d
v1.9.0	linux	arm64	da5edf3b484582c367ef49173296cdcbc3326cc2f1426c176e2d79593717ab53
v1.9.0	linux	amd64	475b0b630253acef1059e2d0958da2ad34996e3883422d9f7be5c04c827fb371
v1.9.0	darwin	arm64	88e30e31ee248751751e78f9d7bb653019ee72a7d4312ba016944c1ae16c62fd
v1.9.0	darwin	amd64	47fc2475a131d96b3bad2bc5d26ca744236fd74f082804add49aefa13b1dd9ce
v1.8.0	windows	amd64	621bba0e77366008d483af70a114f6aaedd68e95661b960423173404f7ed2583
v1.8.0	linux	arm64	c1ff3336a341cf107fbe3d64629bef1da0b12d56f3fbfe52af0f99a3a2be822c
v1.8.0	linux	amd64	571324fbd379ae0f75ce3dad383ff0cd575203e975844e629c22b397ba630965
v1.8.0	darwin	arm64	6c7bec48577528bb023ac4f4df09cc3fd18b90d0748564844968099335299d10
v1.8.0	darwin	amd64	d478fb8e4b189227bf21ebec7f199236e604ab9cff28f04a5960307666cbfcc4
'

# Default Qwen model for a fresh install (small, ~400 MB).
# The Hugging Face file name is lowercase; download_default_model renames
# the fetched file to the PascalCase name config.json refers to.
DEFAULT_MODEL_URL="https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF/resolve/main/qwen2.5-0.5b-instruct-q4_k_m.gguf"
DEFAULT_MODEL_NAME="Qwen2.5-0.5B-Instruct-Q4_K_M.gguf"

# exe_suffix is ".exe" on Windows (Git Bash / MSYS / Cygwin), "" elsewhere.
exe_suffix=""

# ---------------------------------------------------------------- utilities

usage() {
  cat <<EOF
Usage: install.sh [options]

  --version <tag>          Install a specific version (default: latest)
  --dir <path>             Binary install dir (default: \$HOME/.local/bin)
  --model-dir <path>       Model directory (default: \$HOME/GGUF)
  --cache-dir <path>       Cache dir (default: \$HOME/.cache/llama-runner)
  --download-model <url>   Download a specific GGUF model into --model-dir
  --with-default-model     Download the small default Qwen model
  --no-default-model       Do not offer to download any model
  --with-agents            Install ~/.config/agents/AGENTS.md and workflow-policy.md
                           and add @-references to ~/.claude/CLAUDE.md
  --no-agents              Skip agent files
  --with-chat-template     Install qwen-fixed-chat-template.jinja (default)
  --no-chat-template       Skip the chat template file
  --no-config              Do not write ~/.config/llama-runner/config.json
  --allow-unverified-hash  For 'latest' without an embedded hash: trust sha256sums.txt
  -y, --yes                Non-interactive: accept all defaults
  -h, --help               This help

Environment variables:
  LLAMA_RUNNER_VERSION, LLAMA_RUNNER_BIN_DIR, LLAMA_RUNNER_MODEL_DIR,
  LLAMA_RUNNER_CACHE_DIR
EOF
}

log()  { printf '  %s\n' "$*" >&2; }
warn() { printf 'note: %s\n' "$*" >&2; }
die()  { printf 'error: %s\n' "$*" >&2; exit 1; }

# ask_yes_no PROMPT DEFAULT
# Returns 0 for yes, 1 for no. Uses /dev/tty when available, so it works
# under `curl … | sh`. Falls back to DEFAULT in non-interactive mode.
ask_yes_no() {
  prompt="$1"; default="$2"
  if [ ! -t 0 ] && [ ! -e /dev/tty ]; then
    if [ "$default" = "y" ]; then
      return 0
    else
      return 1
    fi
  fi
  printf '%s [%s]: ' "$prompt" "$default" >&2
  if [ -e /dev/tty ]; then
    read -r ans < /dev/tty || ans=""
  else
    read -r ans || ans=""
  fi
  [ -z "$ans" ] && ans="$default"
  case "$ans" in
    [yY]*) return 0 ;;
    *)     return 1 ;;
  esac
}

is_russian_locale() {
  for v in "${LC_ALL:-}" "${LANG:-}"; do
    case "$v" in
      ""|"C"|"POSIX"|"C.UTF-8") continue ;;
    esac
    case "$v" in
      ru*) return 0 ;;
      *)   return 1 ;;
    esac
  done
  return 1
}

# ---------------------------------------------------------------- args

while [ $# -gt 0 ]; do
  case "$1" in
    --version) VERSION="$2"; shift 2 ;;
    --dir) DEST_DIR="$2"; shift 2 ;;
    --model-dir) MODEL_DIR="$2"; shift 2 ;;
    --cache-dir) CACHE_DIR="$2"; shift 2 ;;
    --download-model) DOWNLOAD_MODEL_URL="$2"; shift 2 ;;
    --with-default-model) WANT_DEFAULT_MODEL="yes"; shift ;;
    --no-default-model)   WANT_DEFAULT_MODEL="no"; shift ;;
    --with-agents)        WANT_AGENTS="yes"; shift ;;
    --no-agents)          WANT_AGENTS="no"; shift ;;
    --with-chat-template) WANT_CHAT_TEMPLATE="yes"; shift ;;
    --no-chat-template)   WANT_CHAT_TEMPLATE="no"; shift ;;
    --no-config)          WANT_CONFIG="no"; shift ;;
    --allow-unverified-hash) ALLOW_UNVERIFIED_HASH=1; shift ;;
    -y|--yes) ASSUME_YES=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) usage >&2; die "unknown argument: $1" ;;
  esac
done

# ---------------------------------------------------------------- platform

os=$(uname -s | tr '[:upper:]' '[:lower:]')
case "$os" in
  linux|darwin) ;;
  mingw*|msys*|cygwin*) os=windows ;;
  *) die "unsupported OS: $os (supported: linux, darwin, windows/git-bash)" ;;
esac
arch=$(uname -m)
case "$arch" in
  x86_64|amd64) arch=amd64 ;;
  arm64|aarch64) arch=arm64 ;;
  *) die "unsupported architecture: $arch (supported: amd64, arm64)" ;;
esac
if [ "$os" = "windows" ]; then
  exe_suffix=".exe"
fi

# ---------------------------------------------------------------- version

if [ "$VERSION" = "latest" ]; then
  VERSION=$(curl -fsSL "https://api.github.com/repos/$REPO/releases/latest" \
    | sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -n1)
  [ -n "$VERSION" ] || die "cannot resolve the latest version"
fi
ver_no_v=${VERSION#v}

case "$os" in
  linux|darwin) asset="${BIN_NAME}_${ver_no_v}_${os}_${arch}.tar.gz" ;;
  windows)      asset="${BIN_NAME}_${ver_no_v}_${os}_${arch}.zip" ;;
esac

base="https://github.com/$REPO/releases/download/$VERSION"
raw_base="https://raw.githubusercontent.com/$REPO/$VERSION"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# ---------------------------------------------------------------- download

log "Downloading $asset"
curl -fsSL "$base/$asset" -o "$tmp/$asset"

# ---------------------------------------------------------------- integrity

expected_hash=$(printf '%s\n' "$EMBEDDED_HASHES" \
  | awk -F '\t' -v v="$VERSION" -v o="$os" -v a="$arch" \
      '$1==v && $2==o && $3==a {print $4; exit}')

if [ -n "$expected_hash" ]; then
  actual_hash=$(sha256sum "$tmp/$asset" | awk '{print $1}')
  if [ "$actual_hash" != "$expected_hash" ]; then
    echo "checksum mismatch for $asset" >&2
    echo "  expected: $expected_hash" >&2
    echo "  actual:   $actual_hash" >&2
    exit 1
  fi
  log "checksum OK (embedded)"
else
  if [ "$ALLOW_UNVERIFIED_HASH" -eq 1 ] || [ "$ASSUME_YES" -eq 1 ]; then
    warn "no embedded hash for $VERSION/$os/$arch; falling back to sha256sums.txt"
    curl -fsSL "$base/sha256sums.txt" -o "$tmp/sha256sums.txt"
    ( cd "$tmp" && grep " $asset\$" sha256sums.txt | sha256sum -c - )
  else
    cat >&2 <<MSG
refusing to continue: no embedded hash for $VERSION/$os/$arch.

Pass one of:
  --version <known-tag>       use a tag whose hash is embedded in this script
  --allow-unverified-hash     trust the sha256sums.txt downloaded from the release
MSG
    exit 1
  fi
fi

# ---------------------------------------------------------------- extract

case "$os" in
  linux|darwin) tar -xzf "$tmp/$asset" -C "$tmp" ;;
  windows)      unzip -q "$tmp/$asset" -d "$tmp" ;;
esac
if [ ! -f "$tmp/$BIN_NAME$exe_suffix" ]; then
  die "binary not found inside $asset"
fi

# ---------------------------------------------------------------- install binary

mkdir -p "$DEST_DIR"
install -m 0755 "$tmp/$BIN_NAME$exe_suffix" "$DEST_DIR/$BIN_NAME$exe_suffix"
log "Installed $DEST_DIR/$BIN_NAME$exe_suffix ($VERSION)"

# ---------------------------------------------------------------- dirs

mkdir -p "$MODEL_DIR" "$CACHE_DIR" "$CONFIG_DIR"
chmod 0700 "$MODEL_DIR" "$CACHE_DIR" "$CONFIG_DIR" 2>/dev/null || true

# ---------------------------------------------------------------- config

write_config() {
  md_esc=$(printf '%s' "$MODEL_DIR" | sed 's/[#&\\]/\\&/g')
  cd_esc=$(printf '%s' "$CACHE_DIR" | sed 's/[#&\\]/\\&/g')
  sed -e "s#~/GGUF/#${md_esc}/#g" \
      -e "s#~/.cache/llama-runner/#${cd_esc}/#g" \
      > "$CONFIG_DIR/config.json" <<'JSON'
{
  "host": "127.0.0.1",
  "port": "8080",
  "jinja": true,
  "readyTimeout": "180s",
  "tools": "all",
  "logFile": "~/.cache/llama-runner/llama-server.log",
  "logMaxMB": 50,
  "logKeep": 5,
  "logVerbosity": "3",
  "chatTemplate": "auto",
  "chatTemplateFallback": "~/GGUF/qwen-fixed-chat-template.jinja",
  "proxyAddr": "127.0.0.1:8082",
  "maxRetries": 1,

  "slack": {
    "enabled": false,
    "channel": "#llama-runner",
    "allowedUsers": []
  },

  "model": "~/GGUF/Qwen2.5-0.5B-Instruct-Q4_K_M.gguf",
  "alias": "qwen2.5-0.5b",
  "c": "32768",
  "cacheTypeK": "q4_0",
  "cacheTypeV": "q4_0",
  "fit": "on",
  "b": "2048",
  "ub": "256",
  "fa": "auto",
  "temp": "0.2",
  "parallel": "1",
  "reasoning": "off",
  "description": "General-purpose fallback (Qwen2.5 0.5B), 1 slot, 32K context. Only for medium mixed tasks that are neither code nor prose — code goes to coder, architecture to deep, prose to author.",

  "profiles": {
    "auto": {
      "model": "~/GGUF/Qwen3.5-9B-Agentic-Coder-Q5_K_M.gguf",
      "mode": "auto",
      "alias": "auto",
      "c": "32768",
      "cacheTypeK": "q4_0",
      "cacheTypeV": "q4_0",
      "b": "2048",
      "ub": "512",
      "fa": "auto",
      "parallel": "1",
      "fit": "on",
      "temp": "0",
      "chatTemplate": "auto",
      "reasoning": "off",
      "description": "Planner only — decomposes the task into a JSON plan and assigns every step to another profile. Never executes steps itself. When a step mixes code/config files with prose files, split it into separate steps: code/config → coder, prose → author."
    },
    "deep": {
      "model": "~/GGUF/Qwen3.8-35B-A3B-Q4_K_M.gguf",
      "alias": "qwen3.8-deep",
      "c": "65536",
      "cacheTypeK": "q8_0",
      "cacheTypeV": "q8_0",
      "b": "2048",
      "ub": "1024",
      "fa": "auto",
      "parallel": "1",
      "fit": "on",
      "temp": "0.2",
      "chatTemplate": "auto",
      "reasoning": "on",
      "reasoningBudget": "2048",
      "description": "Slow deep-reasoning model, 1 slot, 64K context. Only for architecture, design docs, review of large diffs, and code changes that require understanding 100K+ tokens of existing code (cross-file refactoring, migrations, legacy comprehension) — never for new code from scratch, tests, or quick edits."
    },
    "coder": {
      "model": "~/GGUF/Qwen3.8-35B-A3B-Q4_K_M.gguf",
      "alias": "qwen3.8-coder",
      "c": "65536",
      "cacheTypeK": "q8_0",
      "cacheTypeV": "q8_0",
      "b": "2048",
      "ub": "1024",
      "fa": "auto",
      "parallel": "1",
      "fit": "on",
      "temp": "0.2",
      "chatTemplate": "auto",
      "reasoning": "off",
      "description": "Default code executor, 1 slot, 64K context. Handles all code plus project setup: go.mod, directory structure, sample data files, implementation, TDD, debugging, tests. Never for architecture, design docs, prose, or cross-file refactoring. Single slot: steps run strictly sequentially — build a linear plan, one step at a time."
    },
    "author": {
      "model": "~/GGUF/Qwen2.5-0.5B-Instruct-Q4_K_M.gguf",
      "alias": "qwen2.5-0.5b-author",
      "c": "32768",
      "b": "2048",
      "ub": "512",
      "fa": "auto",
      "parallel": "1",
      "temp": "0.7",
      "topP": "0.95",
      "fit": "on",
      "reasoning": "off",
      "chatTemplate": "",
      "description": "Prose specialist, 1 slot, 32K context. Only for human-readable prose files: README, essays, reports, articles, fiction, marketing copy. Never for project setup, go.mod, directory structure, data files (including sample .ndjson), code, architecture, or analysis. Single slot: write documents one after another, not in parallel."
    }
  }
}
JSON
  chmod 0600 "$CONFIG_DIR/config.json"
  log "Wrote $CONFIG_DIR/config.json"
}

if [ "$WANT_CONFIG" = "yes" ]; then
  if [ -f "$CONFIG_DIR/config.json" ]; then
    log "Keeping existing $CONFIG_DIR/config.json"
  else
    write_config
  fi
fi

# ---------------------------------------------------------------- chat template

if [ "$WANT_CHAT_TEMPLATE" = "yes" ]; then
  tpl_url="$raw_base/templates/chat-templates/qwen-fixed-chat-template.jinja"
  tpl_dst="$MODEL_DIR/qwen-fixed-chat-template.jinja"
  if [ -f "$tpl_dst" ]; then
    log "Keeping existing $tpl_dst"
  else
    log "Downloading chat template"
    if curl -fsSL "$tpl_url" -o "$tpl_dst"; then
      chmod 0644 "$tpl_dst"
    else
      warn "could not download chat template; llama-server will use the template embedded in the GGUF"
      rm -f "$tpl_dst"
    fi
  fi
fi

# ---------------------------------------------------------------- agents

install_agents() {
  mkdir -p "$AGENTS_DIR" "$HOME/.claude"
  if is_russian_locale; then
    suffix=".ru.md"
  else
    suffix=".md"
  fi
  for name in AGENTS workflow-policy; do
    url="$raw_base/templates/agents/${name}${suffix}"
    dst="$AGENTS_DIR/${name}.md"
    if [ -f "$dst" ]; then
      log "Keeping existing $dst"
      continue
    fi
    log "Downloading $name$suffix → $dst"
    if ! curl -fsSL "$url" -o "$dst"; then
      warn "failed to download $url"
      return 1
    fi
    chmod 0644 "$dst"
  done

  # Merge @-references into ~/.claude/CLAUDE.md without duplicates.
  claude_md="$HOME/.claude/CLAUDE.md"
  tmp_md="$claude_md.tmp.$$"
  {
    echo '@~/.config/agents/AGENTS.md'
    echo '@~/.config/agents/workflow-policy.md'
    if [ -f "$claude_md" ]; then
      grep -vF -e '@~/.config/agents/AGENTS.md' \
              -e '@~/.config/agents/workflow-policy.md' \
              "$claude_md" || true
    fi
  } > "$tmp_md"
  mv "$tmp_md" "$claude_md"
  chmod 0644 "$claude_md"
  log "Updated $claude_md"
}

case "$WANT_AGENTS" in
  yes) install_agents ;;
  no)  log "Skipping agent files (--no-agents)" ;;
  "")
    if [ "$ASSUME_YES" -eq 1 ]; then
      log "Skipping agent files (non-interactive)"
    elif [ -t 0 ] || [ -e /dev/tty ]; then
      if ask_yes_no "Install global AGENTS.md / workflow-policy.md and add @-references to ~/.claude/CLAUDE.md?" "y"; then
        install_agents
      else
        log "Skipping agent files"
      fi
    else
      log "Skipping agent files (no TTY)"
    fi ;;
esac

# ---------------------------------------------------------------- optional model

download_default_model() {
  dst="$MODEL_DIR/$DEFAULT_MODEL_NAME"
  if [ -f "$dst" ]; then
    log "Default model already present: $dst"
    return 0
  fi
  log "Downloading $DEFAULT_MODEL_NAME (~400 MB) via llama-runner -download"
  if ! "$DEST_DIR/$BIN_NAME$exe_suffix" -download "$MODEL_DIR/$DEFAULT_MODEL_URL"; then
    warn "model download failed; run later: $BIN_NAME$exe_suffix -download $MODEL_DIR/$DEFAULT_MODEL_URL"
    return 1
  fi
  # The downloader names files by the URL basename (lowercase); rename the
  # fresh fetch onto the PascalCase name config.json refers to.
  lower_name=$(basename "$DEFAULT_MODEL_URL")
  lower_path="$MODEL_DIR/$lower_name"
  if [ -f "$lower_path" ] && [ "$lower_name" != "$DEFAULT_MODEL_NAME" ]; then
    mv "$lower_path" "$dst"
  fi
}

case "$WANT_DEFAULT_MODEL" in
  yes) download_default_model ;;
  no)  : ;;
  "")
    if [ -n "$DOWNLOAD_MODEL_URL" ]; then
      log "Downloading custom model via llama-runner -download"
      if ! "$DEST_DIR/$BIN_NAME$exe_suffix" -download "$MODEL_DIR/$DOWNLOAD_MODEL_URL"; then
        warn "custom model download failed; run later: $BIN_NAME$exe_suffix -download $MODEL_DIR/$DOWNLOAD_MODEL_URL"
      fi
    elif [ "$ASSUME_YES" -eq 1 ]; then
      :
    elif [ -t 0 ] || [ -e /dev/tty ]; then
      if ask_yes_no "Download the default small Qwen model (~400 MB) now?" "n"; then
        download_default_model
      fi
    fi ;;
esac

# ---------------------------------------------------------------- checks

if ! command -v llama-server >/dev/null 2>&1; then
  warn "'llama-server' was not found in PATH."
  printf '       Install llama.cpp, or let llama-runner do it:\n' >&2
  printf '         %s -update\n' "$DEST_DIR/$BIN_NAME$exe_suffix" >&2
fi

if ! command -v claude >/dev/null 2>&1; then
  warn "'claude' (Claude Code) was not found in PATH."
  printf '       Without it llama-runner still works in server mode (-server),\n' >&2
  printf '       but the interactive Claude Code workflow is unavailable.\n' >&2
  printf '       Install later with: npm i -g @anthropic-ai/claude-code\n' >&2
fi

if ! command -v mcp-search-server >/dev/null 2>&1; then
  warn "'mcp-search-server' was not found in PATH."
  printf '       -webui-mcp-proxy needs it; see https://github.com/SkalaSkalolaz/mcp-search-server\n' >&2
  printf '       Any other MCP server (including a remote one) can be wired via -mcp-config.\n' >&2
fi

case ":$PATH:" in
  *":$DEST_DIR:"*) ;;
  *) warn "add $DEST_DIR to PATH (e.g. export PATH=\"$DEST_DIR:\$PATH\")" ;;
esac

if [ ! -f "$MODEL_DIR/$DEFAULT_MODEL_NAME" ] && [ -z "$(ls -A "$MODEL_DIR" 2>/dev/null)" ]; then
  warn "no model found in $MODEL_DIR yet. Options:"
  printf '         %s -download %s/%s\n' "$DEST_DIR/$BIN_NAME$exe_suffix" "$MODEL_DIR" "$DEFAULT_MODEL_URL" >&2
  printf '         or point -model / config.json at your own GGUF.\n' >&2
fi

# ---------------------------------------------------------------- summary

cat >&2 <<EOF

Installed: $DEST_DIR/$BIN_NAME$exe_suffix ($VERSION)
Config:    $CONFIG_DIR/config.json
Models:    $MODEL_DIR
Cache:     $CACHE_DIR

Verify:
  $DEST_DIR/$BIN_NAME$exe_suffix -version
  $DEST_DIR/$BIN_NAME$exe_suffix -doctor

Start:
  $DEST_DIR/$BIN_NAME$exe_suffix

EOF