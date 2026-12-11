# Notes B01 — builder2
- #24 ports.md: chose 14100–14119. lsof listeners (80, 443, 2019, 5000, 5191, 7000, 7463, 8091, 8790, 8791, 9222, 27036, 47204, ephemeral 49152+), docker: drishti-postgres on 47204, k3d not installed. No other repo claims the block (grep of ~/Projects hit only data files). Rechecked after writing: all 20 ports free.
