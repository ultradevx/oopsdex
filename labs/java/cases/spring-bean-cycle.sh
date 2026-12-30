entry=java/spring/bean-cycle

cause() {
  # Spring Boot can't create these two, because each one needs the other one first.
  write src/main/java/shop/Orders.java <<'E'
  package shop;

  import org.springframework.stereotype.Service;

  @Service
  class Orders {
      private final Customers customers;

      Orders(Customers customers) {
          this.customers = customers;
      }

      String mailFor(String name) {
          return customers.emailOf(name);
      }
  }
E
  write src/main/java/shop/Customers.java <<'E'
  package shop;

  import org.springframework.stereotype.Service;

  @Service
  class Customers {
      private final Orders orders;

      Customers(Orders orders) {
          this.orders = orders;
      }

      String emailOf(String name) {
          return name + "@example.com";
      }

      String lastMail(String name) {
          return orders.mailFor(name);
      }
  }
E
  write src/main/java/shop/Mails.java <<'E'
  package shop;

  import org.springframework.web.bind.annotation.GetMapping;
  import org.springframework.web.bind.annotation.RestController;

  @RestController
  class Mails {
      private final Customers customers;

      Mails(Customers customers) {
          this.customers = customers;
      }

      @GetMapping("/mail")
      String mail(String name) {
          return customers.lastMail(name);
      }
  }
E
}

try() {
  visit '/mail?name=ana' | shows ana@example.com
}

fix_2() {
  # What both need goes into a third bean.
  write src/main/java/shop/Emails.java <<'E'
  package shop;

  import org.springframework.stereotype.Service;

  @Service
  class Emails {
      String emailOf(String name) {
          return name + "@example.com";
      }
  }
E
  sed -i 's/Customers customers/Emails emails/; s/this.customers = customers/this.emails = emails/; s/customers.emailOf/emails.emailOf/' src/main/java/shop/Orders.java
}

fix_4() {
  sed -i 's/Orders(Customers customers)/Orders(@Lazy Customers customers)/
    s/^import org.springframework.stereotype.Service;/import org.springframework.context.annotation.Lazy;\n&/' src/main/java/shop/Orders.java
}
