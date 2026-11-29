# Vector video against codecs: results

Run: 2026-11-29 14:13 UTC to 15:21 UTC, vectorbench v0.1.0+dirty, 24 frames per clip.

Machine: fractal, linux/amd64, 1 CPUs, one-minute load 1.77 at start and 2.05 at end (limit 8.0). core 9 (taskset -c 9); encoders: system ffmpeg 6.1.1; PSNR/VMAF: static ffmpeg 7.0.2 (johnvansickle) sha256 e7e7fb30477f717e6f55f9180a70386c62677ef8a4d4d1a5d948f4098aa3eb99; vtracer 0.6.5 sha256 bb03038db91352f0c4e1212d92e28e51c8258bbc0a644eda04d90e89dabe3880; resvg 0.50.0 sha256 68547165e418c91e9a1dc5a1de056e326df0fdc077ad2ae362e4482b1a0ba383.

Tools:

- ffmpeg: `ffmpeg version 6.1.1-3ubuntu5+esm15 Copyright (c) 2000-2023 the FFmpeg developers`
- ffmpeg_quality: `ffmpeg version 7.0.2-static https://johnvansickle.com/ffmpeg/  Copyright (c) 2000-2024 the FFmpeg developers`
- resvg: `0.50.0`
- svtav1: `SVT [version]:	SVT-AV1 Encoder Lib v1.7.0`
- vp9: `libvpx-vp9))`
- vtracer: `visioncortex VTracer 0.6.5`
- x265: `HEVC encoder version 3.5+1-f0c1022b6`

How to read the tables. **measured**: the number comes from one run. **est.**: size a codec needs for the same quality, interpolated (log of the size, linear in quality) between the two measured settings that bracket it. **<=**: the codec's cheapest measured setting is already above the vector result's quality, so the codec needs at most that much (the ratio is then a lower bound, printed with `>=`). **n/a**: no measured setting of the codec reaches that quality. Sizes are per frame; the vector size is the SVG text, plain and gzip-compressed (a compressed codec stream does not shrink under gzip).

## GlassHalf (cartoon, 1920x1080, 24 frames)

All rows are measured.

| variant | bytes/frame | kbit/s | gzip bytes/frame | PSNR dB | VMAF | encode s | vectorise s/frame | paths/frame | churn | unmatched area |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| PNG lossless | 1337104 | 256724 |  | inf | 100.0 |  |  |  |  |  |
| x264 crf18 | 25964 | 4985 |  | 48.51 | 98.3 | 1.6 |  |  |  |  |
| x264 crf23 | 15362 | 2949 |  | 45.05 | 97.1 | 1.2 |  |  |  |  |
| x264 crf30 | 7980 | 1532 |  | 40.29 | 91.7 | 0.9 |  |  |  |  |
| x264 crf40 | 3539 | 679 |  | 34.05 | 69.1 | 0.6 |  |  |  |  |
| x264 crf51 | 1346 | 258 |  | 28.01 | 17.8 | 0.5 |  |  |  |  |
| x265 crf23 | 14793 | 2840 |  | 47.71 | 98.1 | 0.9 |  |  |  |  |
| x265 crf30 | 7609 | 1461 |  | 43.00 | 95.8 | 0.7 |  |  |  |  |
| x265 crf40 | 3013 | 579 |  | 36.32 | 81.0 | 0.6 |  |  |  |  |
| x265 crf51 | 1160 | 223 |  | 29.73 | 39.0 | 0.6 |  |  |  |  |
| svtav1 crf30 | 13193 | 2533 |  | 49.34 | 98.5 | 18.2 |  |  |  |  |
| svtav1 crf45 | 6734 | 1293 |  | 44.76 | 96.9 | 14.2 |  |  |  |  |
| svtav1 crf60 | 3083 | 592 |  | 39.28 | 89.1 | 14.6 |  |  |  |  |
| svtav1 crf63 | 1950 | 374 |  | 36.35 | 80.5 | 12.6 |  |  |  |  |
| vp9 crf32 | 14351 | 2755 |  | 47.21 | 98.2 | 4.5 |  |  |  |  |
| vp9 crf50 | 5307 | 1019 |  | 40.21 | 92.9 | 6.2 |  |  |  |  |
| vp9 crf63 | 2201 | 423 |  | 34.70 | 76.2 | 5.4 |  |  |  |  |
| vtracer default | 1058411 | 203215 | 374056 | 30.69 | 56.9 |  | 0.85 | 1479 | 0.27 | 0.13 |
| vtracer poster | 1635061 | 313932 | 567822 | 31.47 | 56.3 |  | 2.04 | 2408 | 0.29 | 0.19 |
| vtracer photo | 755320 | 145021 | 274150 | 28.76 | 41.5 |  | 1.80 | 395 | 0.17 | 0.22 |
| vtracer coarse | 163382 | 31369 | 59756 | 23.44 | 24.4 |  | 0.27 | 86 | 0.18 | 0.07 |

Matched VMAF: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 56.85 | 1058411 | 374056 | 2810 (est.) | 1740 (est.) | <= 1950 | <= 2201 | ~608x | ~215x |
| vtracer poster | 56.27 | 1635061 | 567822 | 2779 (est.) | 1717 (est.) | <= 1950 | <= 2201 | ~952x | ~331x |
| vtracer photo | 41.49 | 755320 | 274150 | 2104 (est.) | 1227 (est.) | <= 1950 | <= 2201 | ~615x | ~223x |
| vtracer coarse | 24.37 | 163382 | 59756 | 1524 (est.) | <= 1160 | <= 1950 | <= 2201 | >=141x | >=52x |

Matched PSNR: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 30.69 | 1058411 | 374056 | 2064 (est.) | 1332 (est.) | <= 1950 | <= 2201 | ~794x | ~281x |
| vtracer poster | 31.47 | 1635061 | 567822 | 2339 (est.) | 1492 (est.) | <= 1950 | <= 2201 | ~1096x | ~381x |
| vtracer photo | 28.76 | 755320 | 274150 | 1517 (est.) | <= 1160 | <= 1950 | <= 2201 | >=651x | >=236x |
| vtracer coarse | 23.44 | 163382 | 59756 | <= 1346 | <= 1160 | <= 1950 | <= 2201 | >=141x | >=52x |

## SolLevanteFace (anime, 1920x1080, 24 frames)

All rows are measured.

| variant | bytes/frame | kbit/s | gzip bytes/frame | PSNR dB | VMAF | encode s | vectorise s/frame | paths/frame | churn | unmatched area |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| PNG lossless | 3995704 | 767175 |  | inf | 100.0 |  |  |  |  |  |
| x264 crf18 | 124751 | 23952 |  | 43.76 | 94.5 | 5.1 |  |  |  |  |
| x264 crf23 | 63935 | 12275 |  | 40.87 | 87.0 | 3.7 |  |  |  |  |
| x264 crf30 | 21023 | 4036 |  | 36.86 | 63.2 | 2.4 |  |  |  |  |
| x264 crf40 | 2379 | 457 |  | 32.56 | 13.0 | 0.9 |  |  |  |  |
| x264 crf51 | 450 | 86 |  | 29.05 | 2.6 | 0.6 |  |  |  |  |
| x265 crf23 | 56247 | 10799 |  | 41.67 | 88.8 | 1.4 |  |  |  |  |
| x265 crf30 | 19530 | 3750 |  | 37.78 | 70.8 | 1.1 |  |  |  |  |
| x265 crf40 | 1949 | 374 |  | 33.60 | 25.1 | 0.7 |  |  |  |  |
| x265 crf51 | 523 | 100 |  | 31.58 | 4.2 | 0.5 |  |  |  |  |
| svtav1 crf30 | 39350 | 7555 |  | 41.24 | 86.9 | 66.9 |  |  |  |  |
| svtav1 crf45 | 10038 | 1927 |  | 37.09 | 62.4 | 38.2 |  |  |  |  |
| svtav1 crf60 | 1636 | 314 |  | 34.10 | 27.3 | 18.0 |  |  |  |  |
| svtav1 crf63 | 663 | 127 |  | 33.13 | 14.7 | 13.1 |  |  |  |  |
| vp9 crf32 | 61149 | 11741 |  | 41.23 | 86.5 | 14.7 |  |  |  |  |
| vp9 crf50 | 11594 | 2226 |  | 36.35 | 56.0 | 9.6 |  |  |  |  |
| vp9 crf63 | 1754 | 337 |  | 33.28 | 23.7 | 5.2 |  |  |  |  |
| vtracer default | 2964143 | 569115 | 1079412 | 31.12 | 37.7 |  | 2.40 | 4194 | 0.86 | 0.41 |
| vtracer poster | 3900752 | 748944 | 1420090 | 34.99 | 47.6 |  | 10.32 | 4762 | 0.84 | 0.43 |
| vtracer photo | 369460 | 70936 | 139418 | 26.69 | 18.8 |  | 9.61 | 210 | 0.77 | 0.27 |
| vtracer coarse | 9810 | 1884 | 4165 | 26.11 | 4.6 |  | 0.14 | 7 | 0.64 | 0.02 |

Matched VMAF: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 37.67 | 2964143 | 1079412 | 6938 (est.) | 3679 (est.) | 2794 (est.) | 3973 (est.) | ~1061x | ~386x |
| vtracer poster | 47.64 | 3900752 | 1420090 | 10700 (est.) | 6080 (est.) | 4674 (est.) | 7110 (est.) | ~835x | ~304x |
| vtracer photo | 18.78 | 369460 | 139418 | 3053 (est.) | 1311 (est.) | 889 (est.) | <= 1754 | ~415x | ~157x |
| vtracer coarse | 4.56 | 9810 | 4165 | 615 (est.) | 534 (est.) | <= 663 | <= 1754 | ~18x | ~8x |

Matched PSNR: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 31.12 | 2964143 | 1079412 | 1200 (est.) | <= 523 | <= 663 | <= 1754 | >=5668x | >=2064x |
| vtracer poster | 34.99 | 3900752 | 1420090 | 8150 (est.) | 4185 (est.) | 2806 (est.) | 5011 (est.) | ~1390x | ~506x |
| vtracer photo | 26.69 | 369460 | 139418 | <= 450 | <= 523 | <= 663 | <= 1754 | >=821x | >=310x |
| vtracer coarse | 26.11 | 9810 | 4165 | <= 450 | <= 523 | <= 663 | <= 1754 | >=22x | >=9x |

## Wikipedia (screen, 1920x1080, 24 frames)

All rows are measured.

| variant | bytes/frame | kbit/s | gzip bytes/frame | PSNR dB | VMAF | encode s | vectorise s/frame | paths/frame | churn | unmatched area |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| PNG lossless | 1261709 | 302810 |  | inf | 100.0 |  |  |  |  |  |
| x264 crf18 | 14791 | 3550 |  | 50.54 | 97.0 | 0.7 |  |  |  |  |
| x264 crf23 | 9213 | 2211 |  | 46.30 | 96.2 | 0.6 |  |  |  |  |
| x264 crf30 | 5118 | 1228 |  | 40.32 | 92.6 | 0.6 |  |  |  |  |
| x264 crf40 | 2465 | 592 |  | 31.79 | 75.5 | 0.5 |  |  |  |  |
| x264 crf51 | 646 | 155 |  | 22.92 | 9.0 | 0.5 |  |  |  |  |
| x265 crf23 | 8137 | 1953 |  | 49.07 | 96.8 | 0.6 |  |  |  |  |
| x265 crf30 | 5589 | 1341 |  | 44.03 | 94.9 | 0.5 |  |  |  |  |
| x265 crf40 | 2948 | 708 |  | 35.16 | 84.3 | 0.5 |  |  |  |  |
| x265 crf51 | 842 | 202 |  | 25.05 | 33.5 | 0.4 |  |  |  |  |
| svtav1 crf30 | 7030 | 1687 |  | 53.70 | 97.3 | 19.1 |  |  |  |  |
| svtav1 crf45 | 3395 | 815 |  | 49.75 | 96.9 | 16.6 |  |  |  |  |
| svtav1 crf60 | 2163 | 519 |  | 44.29 | 95.3 | 14.7 |  |  |  |  |
| svtav1 crf63 | 1758 | 422 |  | 41.03 | 93.4 | 14.0 |  |  |  |  |
| vp9 crf32 | 8759 | 2102 |  | 49.65 | 96.7 | 3.5 |  |  |  |  |
| vp9 crf50 | 4856 | 1165 |  | 41.71 | 93.8 | 3.4 |  |  |  |  |
| vp9 crf63 | 2683 | 644 |  | 34.54 | 84.7 | 3.2 |  |  |  |  |
| vtracer default | 972766 | 233464 | 198571 | 24.06 | 28.3 |  | 0.82 | 3179 | 0.03 | 0.01 |
| vtracer poster | 1340297 | 321671 | 328220 | 24.43 | 30.6 |  | 2.96 | 3359 | 0.03 | 0.01 |
| vtracer photo | 331327 | 79518 | 113743 | 18.41 | 0.0 |  | 2.62 | 228 | 0.01 | 0.01 |
| vtracer coarse | 53746 | 12899 | 18770 | 20.37 | 0.0 |  | 0.30 | 33 | 0.01 | 0.00 |

Matched VMAF: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 28.28 | 972766 | 198571 | 953 (est.) | <= 842 | <= 1758 | <= 2683 | >=1155x | >=236x |
| vtracer poster | 30.59 | 1340297 | 328220 | 998 (est.) | <= 842 | <= 1758 | <= 2683 | >=1592x | >=390x |
| vtracer photo | 0.00 | 331327 | 113743 | <= 646 | <= 842 | <= 1758 | <= 2683 | >=513x | >=176x |
| vtracer coarse | 0.00 | 53746 | 18770 | <= 646 | <= 842 | <= 1758 | <= 2683 | >=83x | >=29x |

Matched PSNR: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 24.06 | 972766 | 198571 | 768 (est.) | <= 842 | <= 1758 | <= 2683 | ~1267x | ~259x |
| vtracer poster | 24.43 | 1340297 | 328220 | 812 (est.) | <= 842 | <= 1758 | <= 2683 | ~1651x | ~404x |
| vtracer photo | 18.41 | 331327 | 113743 | <= 646 | <= 842 | <= 1758 | <= 2683 | >=513x | >=176x |
| vtracer coarse | 20.37 | 53746 | 18770 | <= 646 | <= 842 | <= 1758 | <= 2683 | >=83x | >=29x |

## Slides1 (screen, 1920x1080, 24 frames)

All rows are measured.

| variant | bytes/frame | kbit/s | gzip bytes/frame | PSNR dB | VMAF | encode s | vectorise s/frame | paths/frame | churn | unmatched area |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| PNG lossless | 454819 | 109157 |  | inf | 100.0 |  |  |  |  |  |
| x264 crf18 | 27119 | 6509 |  | 46.71 | 98.1 | 1.0 |  |  |  |  |
| x264 crf23 | 19078 | 4579 |  | 42.42 | 97.0 | 0.9 |  |  |  |  |
| x264 crf30 | 11266 | 2704 |  | 36.76 | 92.2 | 0.8 |  |  |  |  |
| x264 crf40 | 5479 | 1315 |  | 29.53 | 68.6 | 0.7 |  |  |  |  |
| x264 crf51 | 1836 | 441 |  | 22.65 | 13.2 | 0.6 |  |  |  |  |
| x265 crf23 | 20467 | 4912 |  | 46.94 | 97.9 | 0.8 |  |  |  |  |
| x265 crf30 | 11822 | 2837 |  | 40.99 | 96.0 | 0.7 |  |  |  |  |
| x265 crf40 | 5052 | 1212 |  | 32.71 | 82.1 | 0.6 |  |  |  |  |
| x265 crf51 | 1629 | 391 |  | 24.44 | 30.5 | 0.5 |  |  |  |  |
| svtav1 crf30 | 19617 | 4708 |  | 50.75 | 98.4 | 15.1 |  |  |  |  |
| svtav1 crf45 | 11964 | 2871 |  | 45.10 | 97.5 | 13.4 |  |  |  |  |
| svtav1 crf60 | 6245 | 1499 |  | 38.16 | 93.2 | 11.9 |  |  |  |  |
| svtav1 crf63 | 4121 | 989 |  | 34.42 | 86.7 | 10.9 |  |  |  |  |
| vp9 crf32 | 22078 | 5299 |  | 44.09 | 98.0 | 4.5 |  |  |  |  |
| vp9 crf50 | 9585 | 2300 |  | 36.12 | 91.9 | 4.9 |  |  |  |  |
| vp9 crf63 | 4339 | 1041 |  | 30.55 | 75.6 | 4.8 |  |  |  |  |
| vtracer default | 1344737 | 322737 | 295678 | 27.27 | 57.7 |  | 0.83 | 4351 | 0.11 | 0.26 |
| vtracer poster | 1594863 | 382767 | 358214 | 27.26 | 57.2 |  | 1.02 | 5227 | 0.11 | 0.26 |
| vtracer photo | 764722 | 183533 | 197743 | 22.90 | 27.8 |  | 0.73 | 1258 | 0.07 | 0.28 |
| vtracer coarse | 156445 | 37547 | 44368 | 19.83 | 0.0 |  | 0.34 | 306 | 0.05 | 0.12 |

Matched VMAF: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 57.65 | 1344737 | 295678 | 4414 (est.) | 2956 (est.) | <= 4121 | <= 4339 | ~455x | ~100x |
| vtracer poster | 57.22 | 1594863 | 358214 | 4377 (est.) | 2928 (est.) | <= 4121 | <= 4339 | ~545x | ~122x |
| vtracer photo | 27.76 | 764722 | 197743 | 2446 (est.) | <= 1629 | <= 4121 | <= 4339 | >=469x | >=121x |
| vtracer coarse | 0.00 | 156445 | 44368 | <= 1836 | <= 1629 | <= 4121 | <= 4339 | >=96x | >=27x |

Matched PSNR: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 27.27 | 1344737 | 295678 | 3829 (est.) | 2400 (est.) | <= 4121 | <= 4339 | ~560x | ~123x |
| vtracer poster | 27.26 | 1594863 | 358214 | 3819 (est.) | 2395 (est.) | <= 4121 | <= 4339 | ~666x | ~150x |
| vtracer photo | 22.90 | 764722 | 197743 | 1912 (est.) | <= 1629 | <= 4121 | <= 4339 | >=469x | >=121x |
| vtracer coarse | 19.83 | 156445 | 44368 | <= 1836 | <= 1629 | <= 4121 | <= 4339 | >=96x | >=27x |

## Debugging (screen, 1920x1080, 24 frames)

All rows are measured.

| variant | bytes/frame | kbit/s | gzip bytes/frame | PSNR dB | VMAF | encode s | vectorise s/frame | paths/frame | churn | unmatched area |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| PNG lossless | 469337 | 112641 |  | inf | 100.0 |  |  |  |  |  |
| x264 crf18 | 15669 | 3761 |  | 50.35 | 97.1 | 0.7 |  |  |  |  |
| x264 crf23 | 11014 | 2643 |  | 45.57 | 95.9 | 0.6 |  |  |  |  |
| x264 crf30 | 6444 | 1547 |  | 39.31 | 91.3 | 0.6 |  |  |  |  |
| x264 crf40 | 3136 | 753 |  | 31.46 | 66.1 | 0.5 |  |  |  |  |
| x264 crf51 | 858 | 206 |  | 24.96 | 2.1 | 0.4 |  |  |  |  |
| x265 crf23 | 14666 | 3520 |  | 49.57 | 96.6 | 0.6 |  |  |  |  |
| x265 crf30 | 9461 | 2271 |  | 43.28 | 94.4 | 0.5 |  |  |  |  |
| x265 crf40 | 4135 | 992 |  | 34.49 | 80.0 | 0.5 |  |  |  |  |
| x265 crf51 | 978 | 235 |  | 26.46 | 25.0 | 0.4 |  |  |  |  |
| svtav1 crf30 | 6464 | 1551 |  | 56.83 | 97.6 | 19.8 |  |  |  |  |
| svtav1 crf45 | 4287 | 1029 |  | 50.16 | 97.0 | 17.7 |  |  |  |  |
| svtav1 crf60 | 2626 | 630 |  | 43.00 | 94.4 | 16.1 |  |  |  |  |
| svtav1 crf63 | 2001 | 480 |  | 39.41 | 90.9 | 15.1 |  |  |  |  |
| vp9 crf32 | 12472 | 2993 |  | 49.07 | 96.7 | 4.0 |  |  |  |  |
| vp9 crf50 | 6233 | 1496 |  | 39.87 | 91.8 | 4.2 |  |  |  |  |
| vp9 crf63 | 2926 | 702 |  | 33.40 | 77.5 | 4.2 |  |  |  |  |
| vtracer default | 1048933 | 251744 | 149541 | 30.48 | 64.3 |  | 0.69 | 3707 | 0.09 | 0.07 |
| vtracer poster | 1504997 | 361199 | 271674 | 30.71 | 64.1 |  | 1.15 | 4554 | 0.10 | 0.10 |
| vtracer photo | 583520 | 140045 | 154374 | 23.74 | 0.2 |  | 0.80 | 653 | 0.10 | 0.08 |
| vtracer coarse | 31401 | 7536 | 8000 | 22.18 | 0.0 |  | 0.20 | 69 | 0.03 | 0.01 |

Matched VMAF: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 64.30 | 1048933 | 149541 | 3023 (est.) | 2741 (est.) | <= 2001 | <= 2926 | >=524x | >=75x |
| vtracer poster | 64.12 | 1504997 | 271674 | 3012 (est.) | 2728 (est.) | <= 2001 | <= 2926 | >=752x | >=136x |
| vtracer photo | 0.23 | 583520 | 154374 | <= 858 | <= 978 | <= 2001 | <= 2926 | >=680x | >=180x |
| vtracer coarse | 0.00 | 31401 | 8000 | <= 858 | <= 978 | <= 2001 | <= 2926 | >=37x | >=9x |

Matched PSNR: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 30.48 | 1048933 | 149541 | 2582 (est.) | 2014 (est.) | <= 2001 | <= 2926 | >=524x | >=75x |
| vtracer poster | 30.71 | 1504997 | 271674 | 2702 (est.) | 2098 (est.) | <= 2001 | <= 2926 | >=752x | >=136x |
| vtracer photo | 23.74 | 583520 | 154374 | <= 858 | <= 978 | <= 2001 | <= 2926 | >=680x | >=180x |
| vtracer coarse | 22.18 | 31401 | 8000 | <= 858 | <= 978 | <= 2001 | <= 2926 | >=37x | >=9x |

## MissionControlClip3 (screen, 1920x1080, 24 frames)

All rows are measured.

| variant | bytes/frame | kbit/s | gzip bytes/frame | PSNR dB | VMAF | encode s | vectorise s/frame | paths/frame | churn | unmatched area |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| PNG lossless | 1549639 | 743827 |  | inf | 100.0 |  |  |  |  |  |
| x264 crf18 | 28881 | 13863 |  | 43.43 | 97.7 | 1.1 |  |  |  |  |
| x264 crf23 | 20193 | 9693 |  | 39.40 | 96.4 | 1.0 |  |  |  |  |
| x264 crf30 | 11531 | 5535 |  | 33.47 | 89.0 | 0.8 |  |  |  |  |
| x264 crf40 | 3857 | 1852 |  | 25.53 | 58.3 | 0.6 |  |  |  |  |
| x264 crf51 | 884 | 424 |  | 19.25 | 2.4 | 0.6 |  |  |  |  |
| x265 crf23 | 19467 | 9344 |  | 42.87 | 97.4 | 0.8 |  |  |  |  |
| x265 crf30 | 11917 | 5720 |  | 37.05 | 94.5 | 0.7 |  |  |  |  |
| x265 crf40 | 4360 | 2093 |  | 28.66 | 72.0 | 0.5 |  |  |  |  |
| x265 crf51 | 1278 | 613 |  | 21.48 | 24.7 | 0.5 |  |  |  |  |
| svtav1 crf30 | 13285 | 6377 |  | 50.23 | 98.2 | 33.9 |  |  |  |  |
| svtav1 crf45 | 7547 | 3622 |  | 45.45 | 97.7 | 29.0 |  |  |  |  |
| svtav1 crf60 | 3946 | 1894 |  | 39.29 | 95.8 | 24.6 |  |  |  |  |
| svtav1 crf63 | 2880 | 1382 |  | 36.18 | 92.5 | 22.7 |  |  |  |  |
| vp9 crf32 | 21976 | 10548 |  | 46.46 | 97.9 | 4.3 |  |  |  |  |
| vp9 crf50 | 10406 | 4995 |  | 38.38 | 95.3 | 4.4 |  |  |  |  |
| vp9 crf63 | 5286 | 2537 |  | 31.55 | 83.9 | 4.5 |  |  |  |  |
| vtracer default | 2503896 | 1201870 | 664447 | 20.24 | 17.7 |  | 1.87 | 6995 | 0.24 | 0.12 |
| vtracer poster | 4380917 | 2102840 | 1290809 | 20.82 | 24.4 |  | 4.05 | 9540 | 0.23 | 0.22 |
| vtracer photo | 1856686 | 891209 | 611261 | 17.52 | 4.7 |  | 3.30 | 1256 | 0.22 | 0.33 |
| vtracer coarse | 210179 | 100886 | 68339 | 17.76 | 2.5 |  | 0.60 | 185 | 0.21 | 0.03 |

Matched VMAF: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 17.74 | 2503896 | 664447 | 1324 (est.) | <= 1278 | <= 2880 | <= 5286 | >=1960x | >=520x |
| vtracer poster | 24.45 | 4380917 | 1290809 | 1579 (est.) | <= 1278 | <= 2880 | <= 5286 | >=3429x | >=1010x |
| vtracer photo | 4.71 | 1856686 | 611261 | 939 (est.) | <= 1278 | <= 2880 | <= 5286 | ~1978x | ~651x |
| vtracer coarse | 2.55 | 210179 | 68339 | 887 (est.) | <= 1278 | <= 2880 | <= 5286 | ~237x | ~77x |

Matched PSNR: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 20.24 | 2503896 | 664447 | 1116 (est.) | <= 1278 | <= 2880 | <= 5286 | ~2244x | ~595x |
| vtracer poster | 20.82 | 4380917 | 1290809 | 1277 (est.) | <= 1278 | <= 2880 | <= 5286 | ~3431x | ~1011x |
| vtracer photo | 17.52 | 1856686 | 611261 | <= 884 | <= 1278 | <= 2880 | <= 5286 | >=2100x | >=691x |
| vtracer coarse | 17.76 | 210179 | 68339 | <= 884 | <= 1278 | <= 2880 | <= 5286 | >=238x | >=77x |

## KristenAndSara (natural, 1280x720, 24 frames)

All rows are measured.

| variant | bytes/frame | kbit/s | gzip bytes/frame | PSNR dB | VMAF | encode s | vectorise s/frame | paths/frame | churn | unmatched area |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| PNG lossless | 1609290 | 772459 |  | inf | 100.0 |  |  |  |  |  |
| x264 crf18 | 9385 | 4505 |  | 43.58 | 95.9 | 0.9 |  |  |  |  |
| x264 crf23 | 3698 | 1775 |  | 41.73 | 93.1 | 0.5 |  |  |  |  |
| x264 crf30 | 1730 | 831 |  | 38.30 | 84.0 | 0.4 |  |  |  |  |
| x264 crf40 | 662 | 318 |  | 32.67 | 56.2 | 0.3 |  |  |  |  |
| x264 crf51 | 278 | 134 |  | 26.15 | 9.7 | 0.2 |  |  |  |  |
| x265 crf23 | 3409 | 1636 |  | 43.05 | 94.9 | 0.5 |  |  |  |  |
| x265 crf30 | 1503 | 721 |  | 40.01 | 88.8 | 0.4 |  |  |  |  |
| x265 crf40 | 617 | 296 |  | 34.66 | 65.9 | 0.3 |  |  |  |  |
| x265 crf51 | 356 | 171 |  | 29.05 | 28.7 | 0.3 |  |  |  |  |
| svtav1 crf30 | 4539 | 2179 |  | 44.72 | 96.5 | 10.0 |  |  |  |  |
| svtav1 crf45 | 2300 | 1104 |  | 43.08 | 94.5 | 7.0 |  |  |  |  |
| svtav1 crf60 | 1019 | 489 |  | 40.05 | 88.4 | 4.9 |  |  |  |  |
| svtav1 crf63 | 665 | 319 |  | 37.95 | 81.8 | 4.3 |  |  |  |  |
| vp9 crf32 | 6155 | 2954 |  | 43.84 | 95.7 | 2.4 |  |  |  |  |
| vp9 crf50 | 1599 | 767 |  | 40.17 | 88.8 | 1.6 |  |  |  |  |
| vp9 crf63 | 675 | 324 |  | 35.98 | 74.2 | 1.3 |  |  |  |  |
| vtracer default | 1421452 | 682297 | 463238 | 27.01 | 46.8 |  | 0.54 | 3200 | 0.63 | 0.35 |
| vtracer poster | 2590485 | 1243433 | 874476 | 32.12 | 59.5 |  | 2.97 | 4117 | 0.61 | 0.38 |
| vtracer photo | 878168 | 421521 | 312306 | 28.14 | 38.5 |  | 2.62 | 412 | 0.52 | 0.33 |
| vtracer coarse | 59914 | 28759 | 22163 | 18.35 | 12.2 |  | 0.10 | 32 | 0.35 | 0.20 |

Matched VMAF: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 46.81 | 1421452 | 463238 | 555 (est.) | 466 (est.) | <= 665 | <= 675 | ~3053x | ~995x |
| vtracer poster | 59.53 | 2590485 | 874476 | 742 (est.) | 562 (est.) | <= 665 | <= 675 | ~4612x | ~1557x |
| vtracer photo | 38.53 | 878168 | 312306 | 476 (est.) | 412 (est.) | <= 665 | <= 675 | ~2131x | ~758x |
| vtracer coarse | 12.21 | 59914 | 22163 | 292 (est.) | <= 356 | <= 665 | <= 675 | ~206x | ~76x |

Matched PSNR: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 27.01 | 1421452 | 463238 | 312 (est.) | <= 356 | <= 665 | <= 675 | ~4562x | ~1487x |
| vtracer poster | 32.12 | 2590485 | 874476 | 615 (est.) | 481 (est.) | <= 665 | <= 675 | ~5386x | ~1818x |
| vtracer photo | 28.14 | 878168 | 312306 | 362 (est.) | <= 356 | <= 665 | <= 675 | >=2465x | >=877x |
| vtracer coarse | 18.35 | 59914 | 22163 | <= 278 | <= 356 | <= 665 | <= 675 | >=215x | >=80x |

## in_to_tree (natural, 1280x720, 24 frames)

All rows are measured.

| variant | bytes/frame | kbit/s | gzip bytes/frame | PSNR dB | VMAF | encode s | vectorise s/frame | paths/frame | churn | unmatched area |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| PNG lossless | 1971825 | 788730 |  | inf | 100.0 |  |  |  |  |  |
| x264 crf18 | 37671 | 15068 |  | 39.29 | 95.0 | 1.9 |  |  |  |  |
| x264 crf23 | 7862 | 3145 |  | 37.31 | 91.6 | 0.9 |  |  |  |  |
| x264 crf30 | 2796 | 1118 |  | 34.73 | 80.6 | 0.5 |  |  |  |  |
| x264 crf40 | 805 | 322 |  | 30.86 | 43.6 | 0.4 |  |  |  |  |
| x264 crf51 | 277 | 111 |  | 26.93 | 3.0 | 0.3 |  |  |  |  |
| x265 crf23 | 8846 | 3539 |  | 38.28 | 93.9 | 0.6 |  |  |  |  |
| x265 crf30 | 2560 | 1024 |  | 35.75 | 86.3 | 0.4 |  |  |  |  |
| x265 crf40 | 569 | 228 |  | 32.03 | 56.3 | 0.3 |  |  |  |  |
| x265 crf51 | 317 | 127 |  | 28.87 | 17.2 | 0.3 |  |  |  |  |
| svtav1 crf30 | 10435 | 4174 |  | 39.47 | 96.9 | 18.8 |  |  |  |  |
| svtav1 crf45 | 4694 | 1878 |  | 38.10 | 94.5 | 11.8 |  |  |  |  |
| svtav1 crf60 | 1545 | 618 |  | 35.59 | 85.4 | 7.5 |  |  |  |  |
| svtav1 crf63 | 759 | 304 |  | 33.95 | 74.6 | 5.9 |  |  |  |  |
| vp9 crf32 | 17230 | 6892 |  | 38.53 | 94.6 | 4.4 |  |  |  |  |
| vp9 crf50 | 2323 | 929 |  | 35.50 | 84.3 | 1.9 |  |  |  |  |
| vp9 crf63 | 590 | 236 |  | 32.74 | 64.0 | 1.2 |  |  |  |  |
| vtracer default | 3438849 | 1375540 | 1106740 | 32.25 | 53.9 |  | 2.64 | 5136 | 0.74 | 0.43 |
| vtracer poster | 3606720 | 1442688 | 1158794 | 32.38 | 54.8 |  | 3.82 | 5336 | 0.74 | 0.45 |
| vtracer photo | 526779 | 210712 | 184621 | 27.55 | 25.3 |  | 3.28 | 194 | 0.48 | 0.23 |
| vtracer coarse | 40701 | 16280 | 14860 | 22.84 | 25.1 |  | 0.09 | 35 | 0.31 | 0.11 |

Matched VMAF: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 53.89 | 3438849 | 1106740 | 1139 (est.) | 549 (est.) | <= 759 | <= 590 | ~6265x | ~2016x |
| vtracer poster | 54.84 | 3606720 | 1158794 | 1175 (est.) | 557 (est.) | <= 759 | <= 590 | ~6478x | ~2081x |
| vtracer photo | 25.29 | 526779 | 184621 | 498 (est.) | 357 (est.) | <= 759 | <= 590 | ~1474x | ~517x |
| vtracer coarse | 25.09 | 40701 | 14860 | 495 (est.) | 356 (est.) | <= 759 | <= 590 | ~114x | ~42x |

Matched PSNR: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 32.25 | 3438849 | 1106740 | 1258 (est.) | 621 (est.) | <= 759 | <= 590 | >=5824x | >=1874x |
| vtracer poster | 32.38 | 3606720 | 1158794 | 1313 (est.) | 655 (est.) | <= 759 | <= 590 | >=6108x | >=1963x |
| vtracer photo | 27.55 | 526779 | 184621 | 328 (est.) | <= 317 | <= 759 | <= 590 | >=1663x | >=583x |
| vtracer coarse | 22.84 | 40701 | 14860 | <= 277 | <= 317 | <= 759 | <= 590 | >=147x | >=54x |

## crowd_run (natural, 1920x1080, 24 frames)

All rows are measured.

| variant | bytes/frame | kbit/s | gzip bytes/frame | PSNR dB | VMAF | encode s | vectorise s/frame | paths/frame | churn | unmatched area |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| PNG lossless | 5280204 | 2112082 |  | inf | 100.0 |  |  |  |  |  |
| x264 crf18 | 145106 | 58042 |  | 36.68 | 98.6 | 5.0 |  |  |  |  |
| x264 crf23 | 65177 | 26071 |  | 33.89 | 92.2 | 3.2 |  |  |  |  |
| x264 crf30 | 25095 | 10038 |  | 29.98 | 73.2 | 2.1 |  |  |  |  |
| x264 crf40 | 6231 | 2492 |  | 24.99 | 30.1 | 1.3 |  |  |  |  |
| x264 crf51 | 1412 | 565 |  | 21.65 | 0.3 | 0.9 |  |  |  |  |
| x265 crf23 | 83514 | 33406 |  | 35.46 | 96.2 | 1.6 |  |  |  |  |
| x265 crf30 | 31118 | 12447 |  | 31.64 | 82.1 | 1.3 |  |  |  |  |
| x265 crf40 | 5634 | 2253 |  | 26.34 | 40.7 | 0.8 |  |  |  |  |
| x265 crf51 | 2014 | 806 |  | 23.66 | 12.2 | 0.6 |  |  |  |  |
| svtav1 crf30 | 95024 | 38009 |  | 36.92 | 99.6 | 99.4 |  |  |  |  |
| svtav1 crf45 | 35642 | 14257 |  | 33.16 | 89.2 | 67.8 |  |  |  |  |
| svtav1 crf60 | 11722 | 4689 |  | 29.25 | 65.0 | 39.8 |  |  |  |  |
| svtav1 crf63 | 6006 | 2402 |  | 27.27 | 48.1 | 29.5 |  |  |  |  |
| vp9 crf32 | 137729 | 55091 |  | 36.73 | 98.7 | 16.4 |  |  |  |  |
| vp9 crf50 | 33133 | 13253 |  | 31.59 | 81.3 | 11.5 |  |  |  |  |
| vp9 crf63 | 8982 | 3593 |  | 27.28 | 48.6 | 8.3 |  |  |  |  |
| vtracer default | 16709174 | 6683669 | 5223633 | 28.09 | 54.1 |  | 11.76 | 32427 | 0.76 | 0.65 |
| vtracer poster | 17309853 | 6923941 | 5419336 | 28.15 | 54.7 |  | 15.11 | 33058 | 0.76 | 0.63 |
| vtracer photo | 5904218 | 2361687 | 2032561 | 24.51 | 21.3 |  | 12.72 | 3216 | 0.70 | 0.59 |
| vtracer coarse | 1374326 | 549730 | 491016 | 21.01 | 11.6 |  | 1.24 | 618 | 0.65 | 0.26 |

Matched VMAF: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 54.09 | 16709174 | 5223633 | 13524 (est.) | 9779 (est.) | 7604 (est.) | 11195 (est.) | ~2197x | ~687x |
| vtracer poster | 54.70 | 17309853 | 5419336 | 13794 (est.) | 10029 (est.) | 7790 (est.) | 11472 (est.) | ~2222x | ~696x |
| vtracer photo | 21.30 | 5904218 | 2032561 | 4023 (est.) | 2796 (est.) | <= 6006 | <= 8982 | ~2111x | ~727x |
| vtracer coarse | 11.59 | 1374326 | 491016 | 2479 (est.) | <= 2014 | <= 6006 | <= 8982 | >=682x | >=244x |

Matched PSNR: bytes per frame a codec needs for the quality of each vectorisation (codec columns are est. / <= / n/a, vector columns are measured).

| vectorisation | quality | vector bytes/frame | gzip bytes/frame | x264 | x265 | SVT-AV1 | VP9 | vector / best codec | gzip vector / best codec |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| vtracer default | 28.09 | 16709174 | 5223633 | 14805 (est.) | 9889 (est.) | 7904 (est.) | 11456 (est.) | ~2114x | ~661x |
| vtracer poster | 28.15 | 17309853 | 5419336 | 15070 (est.) | 10094 (est.) | 8076 (est.) | 11679 (est.) | ~2143x | ~671x |
| vtracer photo | 24.51 | 5904218 | 2032561 | 5033 (est.) | 2785 (est.) | <= 6006 | <= 8982 | ~2120x | ~730x |
| vtracer coarse | 21.01 | 1374326 | 491016 | <= 1412 | <= 2014 | <= 6006 | <= 8982 | >=973x | >=348x |

## Summary by content class

Size of the vectorisation divided by the size of the best codec at the same VMAF (plain SVG; estimated or lower-bound ratios, see the tables above), over every clip and VTracer variant of the class: smallest, median, largest.

| class | comparisons | smallest | median | largest |
|---|---:|---:|---:|---:|
| anime | 4 | 18x | 625x | 1061x |
| cartoon | 4 | 141x | 612x | 952x |
| natural | 12 | 114x | 2164x | 6478x |
| screen | 16 | 37x | 534x | 3429x |

