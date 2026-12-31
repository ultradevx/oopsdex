---
title: The Vulkan swapchain no longer fits the window
match: '(?:^|[^''‘`\w])(?:(?:VK_)?ERROR_OUT_OF_DATE_KHR|ErrorOutOfDateKHR)'
example:
  - 'vkQueuePresentKHR failed with VK_ERROR_OUT_OF_DATE_KHR'
  - 'what():  vk::Queue::presentKHR: ErrorOutOfDateKHR'
links:
  - https://docs.vulkan.org/tutorial/latest/03_Drawing_a_triangle/04_Swap_chain_recreation.html
  - https://docs.vulkan.org/refpages/latest/refpages/source/vkQueuePresentKHR.html
---

## Cause
The window has a new size, so the images of the swapchain don't fit anymore. This is
normal when somebody resizes the window. The program must make a new swapchain.

## Fix
1. Check the result of both calls. `recreate_swapchain` is your own function:
   ```c
   VkResult result = vkAcquireNextImageKHR(device, swapchain, UINT64_MAX,
                                           image_ready, VK_NULL_HANDLE, &image);
   if (result == VK_ERROR_OUT_OF_DATE_KHR) {
       recreate_swapchain();
       return; // try again with the next frame
   }

   // ... draw ...

   result = vkQueuePresentKHR(queue, &present_info);
   if (result == VK_ERROR_OUT_OF_DATE_KHR || result == VK_SUBOPTIMAL_KHR) {
       recreate_swapchain();
   }
   ```
2. In `recreate_swapchain`, do this in order:
   - Wait while the width or height is 0. This is so when the window is minimized.
   - Call `vkDeviceWaitIdle(device)`.
   - Ask for the new size with `vkGetPhysicalDeviceSurfaceCapabilitiesKHR`.
   - Make the new swapchain, with the old one in `oldSwapchain`. Then destroy the old one.
   - Make everything again that has the old size or images: image views, framebuffers and
     the depth image.
3. Call `vkResetFences` only after `vkAcquireNextImageKHR` worked. If you do it before and
   then return, the next `vkWaitForFences` waits forever.

In C++ with `vulkan.hpp`, the same result comes as the exception `vk::OutOfDateKHRError`.
