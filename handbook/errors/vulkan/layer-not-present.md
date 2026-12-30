---
title: A Vulkan layer isn't installed
match: '(?:^|[^''‘`\w])(?:(?:VK_)?ERROR_LAYER_NOT_PRESENT|ErrorLayerNotPresent)'
example:
  - 'vkCreateInstance failed with VK_ERROR_LAYER_NOT_PRESENT'
  - 'what():  vk::createInstance: ErrorLayerNotPresent'
links:
  - https://vulkan.lunarg.com/sdk/home
  - https://docs.vulkan.org/tutorial/latest/03_Drawing_a_triangle/00_Setup/02_Validation_layers.html
  - https://docs.vulkan.org/spec/latest/chapters/extensions.html
---

## Cause
The program asks for a layer, and this computer doesn't have it. Most often, it's
`VK_LAYER_KHRONOS_validation`. It's a tool for developers, and drivers don't bring it.

## Fix
1. Install it. On Ubuntu and Debian: `sudo apt install vulkan-validationlayers`
   On Windows and macOS, it's part of the Vulkan SDK of LunarG.
2. See which layers you have now: `vulkaninfo --summary`
   On Ubuntu, it's in the package `vulkan-tools`.
3. Check the name in your code. `VK_LAYER_LUNARG_standard_validation` is an old name. It's
   `VK_LAYER_KHRONOS_validation` now.
4. The people who use your program don't have the layer. Only ask for it if it exists:
   ```c
   int has_layer(const char *name) {
       uint32_t count = 0;
       vkEnumerateInstanceLayerProperties(&count, NULL);
       VkLayerProperties *layers = malloc(count * sizeof *layers);
       vkEnumerateInstanceLayerProperties(&count, layers);
       int found = 0;
       for (uint32_t i = 0; i < count; i++)
           if (strcmp(layers[i].layerName, name) == 0) found = 1;
       free(layers);
       return found;
   }
   ```
   Then, before `vkCreateInstance` (`info` is your `VkInstanceCreateInfo`):
   ```c
   const char *layer = "VK_LAYER_KHRONOS_validation";
   if (has_layer(layer)) {
       info.enabledLayerCount = 1;
       info.ppEnabledLayerNames = &layer;
   }
   ```
