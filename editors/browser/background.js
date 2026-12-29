// Adds "Explain with Oopsdex" to the menu of a selected text, and opens a small window with the
// answer. It is a window of the extension and not a part of the page. So it works on every page,
// needs no permission for any of them, and no page can see it.

const waiting = new Map(); // the text for each window that is about to ask for it

chrome.runtime.onInstalled.addListener(() => {
  chrome.contextMenus.removeAll(() => { // an update would add it a second time
    chrome.contextMenus.create({ id: "explain", title: "Explain with Oopsdex", contexts: ["selection"] });
  });
});

chrome.contextMenus.onClicked.addListener(({ selectionText }) => {
  // Not in the address: that would keep the text in the history of the browser.
  const id = crypto.randomUUID();
  waiting.set(id, selectionText ?? "");
  chrome.windows.create({ url: chrome.runtime.getURL(`box.html?${id}`), type: "popup", width: 600, height: 700 });
});

chrome.runtime.onMessage.addListener((id, sender, answer) => {
  answer(waiting.get(id) ?? "");
  waiting.delete(id);
});
