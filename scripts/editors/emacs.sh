#!/usr/bin/env bash
# Opens a file with a problem in Emacs, and adds oopsdex:ignore.
. "$(dirname "$0")/project.sh"

settings elisp > "$HOME/init.el"
cat > "$HOME/test.el" <<'END'
(require 'eglot)
(defun wait-for (what test)
  (let ((end (+ (float-time) 10)))
    (while (not (funcall test))
      (when (> (float-time) end) (error "%s never happened: %S" what (buffer-string)))
      (accept-process-output nil 0.05))))
(setq eglot-sync-connect 10 eglot-confirm-server-edits nil)
(find-file "app.js")
(js-mode)
(apply #'eglot--connect (eglot--guess-contact))
(flymake-mode 1)
(wait-for "the problem" (lambda () (flymake-start) (= 1 (length (flymake-diagnostics)))))
(let ((problem (car (flymake-diagnostics))))
  (message "%s" (flymake-diagnostic-text problem))
  (unless (= (line-number-at-pos (flymake-diagnostic-beg problem)) 2) (error "the line is wrong"))
  (goto-char (flymake-diagnostic-beg problem)))
(let* ((actions (eglot-code-actions (point) (point)))
       (ignore (seq-find (lambda (a) (string-search "oopsdex:ignore" (plist-get a :title))) actions)))
  (eglot-execute (eglot--current-server-or-lose) ignore))
(wait-for "the comment" (lambda () (string-search "; // oopsdex:ignore\n" (buffer-string))))
;; Eglot sends a change when nobody types for a moment. Without a window, Emacs never thinks so.
(eglot--signal-textDocument/didChange)
(wait-for "the end of the problem" (lambda () (flymake-start) (null (flymake-diagnostics))))
(message "Emacs: ok")
END
emacs --version | head -1
timeout 60 emacs --batch -l "$HOME/init.el" -l "$HOME/test.el"
