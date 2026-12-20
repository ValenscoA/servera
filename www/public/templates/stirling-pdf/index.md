# Stirling-PDF on Servera

Merge, split, convert, sign and edit PDF files in the browser.

- Category: Productivity
- License: MIT
- Website: https://www.stirlingpdf.com
- Template: https://github.com/servera-build/servera/tree/main/templates/stirling-pdf
- Deployed and checked on a test server every night.

## What it creates

- Stirling-PDF: on its own domain (`stirlingtools/stirling-pdf:3.6.0`)

Generated for it: STIRLING_ADMIN_PASSWORD.

## The first sign-in

admin with STIRLING_ADMIN_PASSWORD. The account is made on the first start only, so change the password, and add other users, in its settings. It wants about 4 GB of memory for OCR and office conversions.

## Start it

On a Servera installation: New Project → Template → Stirling-PDF, or `servera add -t stirling-pdf`.
