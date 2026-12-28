// Oopsdex example: The React Native app saves a login token without encryption
//
// Open this file in VS Code with the Oopsdex extension. The AsyncStorage.setItem line
// below is underlined. Move the mouse over it to read why.

import AsyncStorage from '@react-native-async-storage/async-storage';
import { useState } from 'react';
import { Button, TextInput, View } from 'react-native';

export default function LoginScreen({ navigation }) {
  const [email, setEmail] = useState('');
  const [secretWord, setSecretWord] = useState('');

  async function logIn() {
    const answer = await fetch('https://api.example.com/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password: secretWord }),
    });
    const { token } = await answer.json();
    await AsyncStorage.setItem('token', token);
    navigation.replace('Home');
  }

  return (
    <View>
      <TextInput placeholder="Email" value={email} onChangeText={setEmail} />
      <TextInput placeholder="Password" secureTextEntry value={secretWord} onChangeText={setSecretWord} />
      <Button title="Log in" onPress={logIn} />
    </View>
  );
}
