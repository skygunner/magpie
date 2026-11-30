86f02fc5ac6b934b2351d711b4fcb0dd11405dad
d165cca2acba98aa26ce278cd03c38e12dda3dd0
sessions: resume reading after damaged zstd frames (#4144)

Keep the session and usage records read before the damage. Find the next complete frame and resume when it decodes, clearing the partial line and saved offset from the lost frame. Leave the tail in place when no later frame can be read.

Bump the DSH-only session and call parser versions. Cover ordinary frame damage, consistent terminal waits and incremental reads with compressed fixtures.

(cherry picked from commit 7a1054161c6423d2a6cd58b160e6f639360fe1cf)

