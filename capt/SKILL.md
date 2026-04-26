---
name: capt
description: >
  CLI tool for captcha recognition via third-party VLM (OpenAI-compatible API).
  Use when the user needs to: (1) recognize a captcha image, (2) extract text from
  a verification image, (3) perform automated captcha solving in penetration
  testing or automation workflows, or (4) any task mentioning "capt", "captcha",
  "验证码", or "verification code" together with an image file.
---

# Capt

Command-line tool that sends an image to a VLM endpoint and returns the recognized
verification code as JSON.

## Usage

```bash
./capt -f <image-path>
```

Output format:

```json
{"ok":true,"captcha":"EXAMPLE"}
```

On failure:

```json
{"ok":false,"error":"..."}
```

## Configuration

`capt` reads a TOML config file in the following order (first found wins):

1. `./capt.toml` (current working directory)
2. `$HOME/.config/capt/capt.toml`
3. `/etc/capt/capt.toml`

If none exist, it errors out and prints the searched paths.

### Config fields

```toml
endpoint = "http://chgpu:1235"      # OpenAI-compatible API base URL
api_key = ""                        # Bearer token (optional)
model = "default"                   # Model name
prompt = "请识别图片中的验证码，只返回验证码文本，不要任何解释。"
```

## How Kimi uses this tool

1. Ensure `capt.toml` is present in one of the search paths
2. Run `./capt -f <path>` and capture stdout
3. Parse the JSON result
   - If `ok` is `true`, use `captcha` value
   - If `ok` is `false`, report the `error` to the user

## Important limitations

- **VLM-based recognition**: `capt` relies on a third-party vision-language model.
  Results are probabilistic and may be incorrect, especially for distorted or
  heavily obfuscated captchas.
- Always treat the returned `captcha` as a best-effort guess, not a guaranteed
  correct answer.

## Notes

- Supported image formats: PNG, JPEG, GIF, WebP
- The image is Base64-encoded into an OpenAI Chat Completions `image_url` message
- The endpoint must expose `/v1/chat/completions`
