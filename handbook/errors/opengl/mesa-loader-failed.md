---
title: Linux can't load the graphics driver of Mesa
match: 'MESA-LOADER: failed to open '
example:
  - 'libGL error: MESA-LOADER: failed to open swrast: /usr/lib/dri/swrast_dri.so: cannot open shared object file: No such file or directory (search paths /usr/lib/x86_64-linux-gnu/dri:\$${ORIGIN}/dri:/usr/lib/dri, suffix _dri)'
  - 'MESA-LOADER: failed to open dri: /usr/lib/x86_64-linux-gnu/gbm/dri_gbm.so: cannot open shared object file: No such file or directory (search paths /usr/lib/x86_64-linux-gnu/gbm, suffix _gbm)'
links: https://docs.mesa3d.org/envvars.html
---

## Cause
Mesa is the OpenGL driver for Intel, AMD and many other graphics cards. The program wants
to load a part of it, like `iris` or `swrast`, and can't. The part isn't installed, which
is common in Docker, or Conda brings an old library that doesn't fit.

## Fix
1. Install the driver. On Ubuntu and Debian:
   `sudo apt install libgl1-mesa-dri libgbm1`
2. If you use Conda, its `libstdc++` can be older than the driver needs. Then the error
   often says `GLIBCXX_... not found`. Install a newer one in your Conda environment:
   `conda install -c conda-forge "libstdcxx-ng>=14"`
3. Still there? The message often shows only the last folder, so its reason can be wrong.
   This shows all of them:
   `LIBGL_DEBUG=verbose glxinfo -B`
   `glxinfo` is in the package `mesa-utils`. A line with `version GLIBCXX_... not found`
   and a path of Conda means that step 2 is the right one.

Don't copy or link `swrast_dri.so` from another folder by hand. After the next update of
Mesa, the versions may not fit together anymore.
