# Elk in the First Snow

![Elk in the First Snow](preview.jpg)

A bull elk pauses in falling snow. Its flank rises and falls, it blinks slowly, looks around, flicks an ear now and then, and its breath steams in the cold. The snowy field and the trees behind it stay still.

> **Prompt:** *"Make this elk come alive. Keep it calm: it has just stopped to look."*

## The picture

*Elk in snow at Julia Butler Hansen refuge* by the U.S. Fish and Wildlife Service (USFWS Pacific), 4910x3262. **Public domain.** [Wikimedia Commons](https://commons.wikimedia.org/wiki/File:Elk_in_snow_at_Julia_Butler_Hansen_refuge_(51854541046).jpg). Cropped to 16:9 for the wallpaper.

## How it was made

Two calls; the arguments are in [`example.json`](example.json) under `analyze` and `animate`.

- `analyze_picture` got one point for each living part: the body, the head, the eye, both ears, the nose, the jaw and the hair of the neck. It measured the outlines, cut the elk out, filled in the background behind it and painted the closed eyelid from the fur around the eye.
- `animate_image` got the name of that analysis and only what the elk does not have itself: two depths of snow, a puff of breath at the nose, a slow drift, a vignette and quiet wind.

Every motion has a rhythm and a limit of its own: one breath takes five seconds, blinks come at uneven intervals, and the head turns by a few degrees at most.

`analyze_picture` asks before it downloads its models the first time (about 610 MB). The end-to-end test skips this example where they are not installed.
