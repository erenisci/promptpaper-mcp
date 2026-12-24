# What the painter is told

The painter (FLUX.2 klein) does not take words but the numbers a language
model (Qwen3 4B, Apache-2.0) turns them into. Promptpaper only ever says one of
two sentences, so their numbers are kept here and nobody has to download the
2.5 GB language model.

- `lashes.gz`: "Close both eyes fully, as if asleep, so that no iris is
  visible. Change only the eyelids. Keep the rest of the picture unchanged: the
  same rendering and shading, the same eyebrows, face, hair, pose, colors and
  light."
- `plain.gz`: "Close both eyes of this character, so that no iris is visible.
  Each closed eye is only one smooth curved dark line on plain skin in the
  color of the face. Keep the rest of the picture unchanged: the same rendering
  and shading, the same eyebrows, face, hair, pose, colors and light."

Each file is 512 rows of 7680 numbers: the first row as float32, then one
float32 scale for each column, then the other rows as int8. To make new ones,
run `encode_prompt` of stable-diffusion.cpp with the text encoder
`unsloth/Qwen3-4B-GGUF` (Q4_K_M) and save `condition.crossattn`.
