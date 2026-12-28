// Oopsdex example: JavaScript puts a variable into the page as HTML (XSS)
//
// Open this file in VS Code with the Oopsdex extension. The innerHTML line below is
// underlined. Move the mouse over it to read why.

const form = document.querySelector("#guest-form");
const list = document.querySelector("#guests");

// Adds the name from the form to the guest list on the page.
form.addEventListener("submit", (event) => {
  event.preventDefault();
  const name = form.elements.name.value.trim();
  if (name === "") {
    return;
  }
  list.innerHTML = `<li>${name}</li>`;
  form.reset();
});
