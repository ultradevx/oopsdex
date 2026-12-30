---
title: A Vulkan extension isn't available here
match: '(?:^|[^''‘`\w])(?:(?:VK_)?ERROR_EXTENSION_NOT_PRESENT|ErrorExtensionNotPresent)'
example:
  - 'vkCreateInstance failed with VK_ERROR_EXTENSION_NOT_PRESENT'
  - 'what():  vk::createInstance: ErrorExtensionNotPresent'
links:
  - https://docs.vulkan.org/guide/latest/enabling_extensions.html
  - https://docs.vulkan.org/spec/latest/chapters/extensions.html
---

## Cause
The list of extensions has a name that the driver doesn't know, or that belongs in the
other list. There is one list for the instance and one for the device.

## Fix
1. Find the name. This prints it: `VK_LOADER_DEBUG=error ./app`
2. `VK_KHR_swapchain` is an extension of the device. Put it into the list for
   `vkCreateDevice`, not for `vkCreateInstance`.
3. For the window, don't write the names yourself. They are different on Linux, Windows
   and macOS. Ask the library that makes the window, like GLFW. `info` is your
   `VkInstanceCreateInfo`:
   ```c
   uint32_t count = 0;
   const char **names = glfwGetRequiredInstanceExtensions(&count);
   info.enabledExtensionCount = count;
   info.ppEnabledExtensionNames = names;
   ```
   With SDL, it's `SDL_Vulkan_GetInstanceExtensions`.
4. Look at what the computer has: `vulkaninfo | grep VK_KHR_swapchain`
   On Ubuntu, `vulkaninfo` is in the package `vulkan-tools`.
5. If `vkCreateDevice` fails and the name isn't in the list, the graphics card or its
   driver can't do this. Update the driver, choose another graphics card in the code, or
   leave the extension out if your program works without it.

In code, `vkEnumerateInstanceExtensionProperties` and
`vkEnumerateDeviceExtensionProperties` give you the two lists.
