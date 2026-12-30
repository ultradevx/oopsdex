---
title: Spring beans depend on each other in a cycle
match: 'The dependencies of some of the beans in the application context form a cycle'
example: 'The dependencies of some of the beans in the application context form a cycle:'
links: https://docs.spring.io/spring-framework/reference/core/beans/dependencies/factory-collaborators.html
---

## Cause
Two or more Spring beans require each other during startup (for example, `ServiceA`
injects `ServiceB` in its constructor and `ServiceB` injects `ServiceA`), so Spring
cannot decide which bean to create first.

## Fix
1. Read the dependency diagram printed below the message to find the loop.
2. Move the shared logic into a third bean that both services inject, breaking the
   cycle.
3. If an event or callback causes the back-reference, use Spring's
   `ApplicationEventPublisher` instead of injecting the other service directly.
4. As a temporary workaround, add `@Lazy` on one constructor parameter so Spring
   injects a proxy first. Setting `spring.main.allow-circular-references=true` doesn't
   help if the beans need each other in their constructors. Without constructors, it
   only hides the design problem.
