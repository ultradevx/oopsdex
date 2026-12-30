---
title: Spring can't find the bean that your class needs
match: 'No qualifying bean of type ''[^'']+'' available(?:[^:]|: expected at least 1|$)|required a bean of type ''[^'']+'' that could not be found'
example:
  - 'org.springframework.beans.factory.NoSuchBeanDefinitionException: No qualifying bean of type ''com.example.shop.CartService'' available'
  - 'Parameter 0 of constructor in com.example.shop.CartController required a bean of type ''com.example.shop.CartService'' that could not be found.'
links:
  - https://docs.spring.io/spring-boot/reference/using/structuring-your-code.html
  - https://docs.spring.io/spring-boot/reference/using/spring-beans-and-dependency-injection.html
---

## Cause
One of your classes asks for an object of the type in the message. Spring only hands out
objects that it made itself, called beans, and it has none of this type.

## Fix
1. Put `@Service` or `@Component` above the class. If the type is an interface, put it
   above the class that implements it, not above the interface.
2. Check the package. Spring only looks in the package of your `@SpringBootApplication`
   class and in the packages below it. With the application in `com.example.shop`, a class
   in `com.example.shop.cart` is found, and one in `com.other` isn't. Move it.
3. If the class comes from a library, you can't put a word above it. Make the bean
   yourself, in a class with `@Configuration`:
   ```java
   @Bean
   public Clock clock() {
       return Clock.systemUTC();
   }
   ```
4. For a repository, let the interface extend `JpaRepository`. Then Spring makes it.
5. If there is `@Profile` or `@ConditionalOn...` above the class, it's only used when that
   fits. The log says at the start which profile is active.
6. In a test with `@WebMvcTest`, services aren't loaded. Add one with `@MockitoBean`.

Don't write `@Autowired(required = false)` to silence it. The program then starts, and
fails later with a `NullPointerException`.
