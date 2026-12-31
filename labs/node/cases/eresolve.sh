entry=js/npm/eresolve

cause() {
  # react-dom 18 needs react 18, but the project has react 19.
  npm pkg set dependencies.react=^19.0.0 dependencies.react-dom=^18.0.0
}

try() {
  npm install
}

fix_2() {
  npm install react@19 react-dom@19
}

fix_3() {
  # react-dom 18 doesn't support react 19. The newest release does.
  npm view react-dom peerDependencies
  npm install react-dom@latest
}
