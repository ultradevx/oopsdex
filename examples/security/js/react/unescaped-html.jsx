// Oopsdex example: A React component prints HTML without escaping it (XSS)
//
// Open this file in VS Code with the Oopsdex extension. The line with
// dangerouslySetInnerHTML below is underlined. Move the mouse over it to read why.

import { useEffect, useState } from "react";

export default function Comments({ postId }) {
  const [comments, setComments] = useState([]);

  useEffect(() => {
    fetch(`/api/posts/${postId}/comments`)
      .then((answer) => answer.json())
      .then(setComments);
  }, [postId]);

  return (
    <section>
      <h2>Comments</h2>
      {comments.map((comment) => (
        <div key={comment.id} dangerouslySetInnerHTML={{ __html: comment.body }} />
      ))}
    </section>
  );
}
