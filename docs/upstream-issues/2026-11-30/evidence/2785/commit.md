2ba6e8f66357c67d0d8e75a4522909beed27c73b
d165cca2acba98aa26ce278cd03c38e12dda3dd0
gui: restore window place before screens are cached (#2785)

Read AppKit work areas on the main thread when Wails has not populated its screen cache, preserving the existing off-screen fallback. Based on 3e93c30ea and the approach contributed by pluo.

Co-authored-by: pluo <3425736+pluo@users.noreply.github.com>

