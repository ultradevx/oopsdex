// Oopsdex example: A React component prints HTML without escaping it (XSS) (Next.js)
//
// Open this file in VS Code with the Oopsdex extension. The dangerouslySetInnerHTML line
// below is underlined. Move the mouse over it to read why:
// a comment with HTML in it can run a script in every visitor's browser.

type Props = { comment: { author: string; html: string } };

export async function getServerSideProps() {
  const response = await fetch('https://api.example.com/comments/latest');
  return { props: { comment: await response.json() } };
}

export default function CommentPage({ comment }: Props) {
  return (
    <main>
      <h1>{comment.author}</h1>
      <div dangerouslySetInnerHTML={{ __html: comment.html }} />
    </main>
  );
}
