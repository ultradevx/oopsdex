---
title: Vulkan finds no driver that it can use
match: '(?:^|[^''‘`\w])(?:(?:VK_)?ERROR_INCOMPATIBLE_DRIVER|ErrorIncompatibleDriver)'
example:
  - 'vkCreateInstance failed with VK_ERROR_INCOMPATIBLE_DRIVER'
  - 'what():  vk::createInstance: ErrorIncompatibleDriver'
links:
  - https://docs.vulkan.org/spec/latest/chapters/initialization.html
  - https://github.com/KhronosGroup/Vulkan-Loader/blob/main/docs/LoaderDriverInterface.md
---

## Cause
No Vulkan driver is installed for the graphics card. On a Mac, the driver is MoltenVK. It
doesn't have all of Vulkan, and the program must say that this is fine.

## Fix
1. On macOS, the instance needs an extension and a flag. One alone isn't enough. `info` is
   your `VkInstanceCreateInfo`:
   ```c
   const char *extensions[] = { "VK_KHR_portability_enumeration" };
   info.enabledExtensionCount = 1;
   info.ppEnabledExtensionNames = extensions;
   info.flags |= VK_INSTANCE_CREATE_ENUMERATE_PORTABILITY_BIT_KHR;
   ```
   Add the extension to those that your window needs. MoltenVK itself comes with the
   Vulkan SDK of LunarG.
2. On Ubuntu and Debian, install the driver for Intel and AMD. It also has one that works
   without a graphics card, for example in Docker:
   `sudo apt install mesa-vulkan-drivers`
   For NVIDIA, install the driver of NVIDIA.
3. On Windows, install the newest driver from Intel, AMD or NVIDIA.
4. Look at the variables `VK_DRIVER_FILES` and `VK_ICD_FILENAMES`. If one of them names a
   file that doesn't exist, Vulkan finds no driver. Remove it:
   `unset VK_DRIVER_FILES VK_ICD_FILENAMES`

To see if it works now, run `vulkaninfo --summary`. On Ubuntu, it's in the package
`vulkan-tools`. If not, `VK_LOADER_DEBUG=error ./app` tells you more about the reason.
