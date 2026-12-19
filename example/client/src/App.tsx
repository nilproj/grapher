import { gql, type TypedDocumentNode } from '@apollo/client';
import { useSuspenseQuery } from '@apollo/client/react';

import './App.css';

const HELLO: TypedDocumentNode<{ hello: string }> = gql`
  query {
    hello
  }
`
const App = () => {
  const { data } = useSuspenseQuery(HELLO)

  return (
    <div className="content">
      <h1>{data.hello}</h1>
      <p>Start building amazing things with Grapher.</p>
    </div>
  );
};

export default App;
