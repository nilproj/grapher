import { gql, type TypedDocumentNode } from '@apollo/client';
import { useSubscription, useSuspenseQuery } from '@apollo/client/react';

import './App.css';

const HELLO: TypedDocumentNode<{ hello: string }> = gql`
  query {
    hello
  }
`

const ON_TICK: TypedDocumentNode<{ tick: string }> = gql`
  subscription {
    tick
  }
`

function Hello() {
  const { data } = useSuspenseQuery(HELLO)
  return <h1>{data.hello}</h1>
}

function Ticker() {
  const { data } = useSubscription(ON_TICK)
  return <p>Tick: {data?.tick}</p>
}

const App = () => {
  return (
    <div className="content">
      <Hello />
      <p>Start building amazing things with Grapher.</p>
      <Ticker />
    </div>
  );
};

export default App;
