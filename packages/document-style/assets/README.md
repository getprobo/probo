# Built PDF assets

`npm --workspace @probo/document-style run build` writes the PDF renderer's
font stylesheet and Mermaid build here. They are not committed.

This file keeps the directory in every checkout, so the Go package that embeds
it builds anywhere. Without the built files, printed documents fall back to the
renderer's default fonts and leave Mermaid diagrams as source text.
