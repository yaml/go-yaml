# YAML textarea

Adapted from Charmbracelet Bubbles v0.20.0's textarea.
The upstream MIT license is retained in LICENSE.

Local changes preserve input characters and invalid UTF-8 bytes, remove the
99-line default limit, display control characters safely, size line numbers
from the buffer, and expose cursor placement using viewport coordinates.
Paste uses the same lossless insertion path.
Other editing and rendering behavior follows upstream.

When updating upstream, retain these changes and run the lossless input and
scrolled/wrapped mouse regression tests.
