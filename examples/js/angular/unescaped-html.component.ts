// Oopsdex example: An Angular app switches the protection against foreign HTML off (XSS)
//
// Open this file in VS Code with the Oopsdex extension. The line with
// bypassSecurityTrustHtml below is underlined. Move the mouse over it to read why.

import { Component, Input, OnChanges } from '@angular/core';
import { DomSanitizer, SafeHtml } from '@angular/platform-browser';

@Component({
  selector: 'app-comment',
  standalone: true,
  template: `<article class="comment" [innerHTML]="html"></article>`,
})
export class CommentComponent implements OnChanges {
  @Input() comment = '';
  html: SafeHtml = '';

  constructor(private sanitizer: DomSanitizer) {}

  ngOnChanges(): void {
    this.html = this.sanitizer.bypassSecurityTrustHtml(this.comment);
  }
}
