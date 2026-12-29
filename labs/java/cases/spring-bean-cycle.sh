entry=java/spring/bean-cycle

cause() {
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
  build_shop
}

try() {
  starts
}

fix() {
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
  build_shop
}
