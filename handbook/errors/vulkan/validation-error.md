---
title: A Vulkan call breaks a rule of the Vulkan spec
match:
  - 'Validation Error: \[ (?:VUID|UNASSIGNED|SYNC|BestPractices)-\w'
  - '\.html#VUID-\w|\[ VUID-\w'
example:
  - 'Validation Error: [ VUID-vkResetCommandBuffer-commandBuffer-00046 ] | MessageID = 0xc5c07f7'
  - 'The Vulkan spec states: size must be greater than 0 (https://docs.vulkan.org/spec/latest/chapters/resources.html#VUID-VkBufferCreateInfo-size-00912)'
links:
  - https://docs.vulkan.org/guide/latest/validation_overview.html
  - https://github.com/KhronosGroup/Vulkan-ValidationLayers
---

## Cause
Vulkan itself doesn't check your calls. The validation layer does, and it found a mistake.
The name that starts with `VUID` is the name of the rule.

## Fix
1. Start with the first message. Later ones often come from it.
2. Read three parts of it:
   - The call, like `vkCreateBuffer():`
   - What is wrong, like `pCreateInfo->size is zero`
   - The rule, after `The Vulkan spec states:`. The link at the end opens it.
3. Change the value that the message names. In this example, the buffer gets the size 0,
   maybe because a list is still empty.
4. You don't know which line of your code it is? Put a breakpoint in your debug callback
   (`pfnUserCallback` of `VK_EXT_debug_utils`). The call stack then shows your function.
5. The message has a `VUID`, but you didn't write the program? Then only its developers
   can fix it. Look for an update, or send them the whole message.

Don't just switch the layer off. The message is gone then, but the mistake isn't. On
another graphics card, the program can crash or show a wrong picture.
