import React, {useState} from 'react';
import {View, Text, TextInput, TouchableOpacity, StyleSheet, Alert} from 'react-native';
import {useAuth} from '../../store/AuthContext';

const LoginScreen = ({navigation}: any) => {
  const {signIn} = useAuth();
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);

  const handleLogin = async () => {
    if (!username || !password) {
      Alert.alert('提示', '请输入用户名和密码');
      return;
    }
    setLoading(true);
    try {
      await signIn(username, password);
    } catch (err: any) {
      Alert.alert('登录失败', err?.message || '请检查用户名和密码');
    } finally {
      setLoading(false);
    }
  };

  return (
    <View style={styles.container}>
      <Text style={styles.title}>🍽️ 饭搭子</Text>
      <Text style={styles.subtitle}>找到口味相投的人，一起约饭</Text>

      <TextInput
        style={styles.input}
        placeholder="用户名"
        value={username}
        onChangeText={setUsername}
        autoCapitalize="none"
      />
      <TextInput
        style={styles.input}
        placeholder="密码"
        value={password}
        onChangeText={setPassword}
        secureTextEntry
      />

      <TouchableOpacity style={styles.button} onPress={handleLogin} disabled={loading}>
        <Text style={styles.buttonText}>{loading ? '登录中...' : '登录'}</Text>
      </TouchableOpacity>

      <TouchableOpacity onPress={() => navigation.navigate('Register')}>
        <Text style={styles.link}>还没有账号？去注册</Text>
      </TouchableOpacity>
    </View>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, justifyContent: 'center', padding: 24, backgroundColor: '#FFF8F0'},
  title: {fontSize: 36, fontWeight: 'bold', textAlign: 'center', color: '#FF6B35', marginBottom: 8},
  subtitle: {fontSize: 16, textAlign: 'center', color: '#666', marginBottom: 40},
  input: {
    borderWidth: 1, borderColor: '#DDD', borderRadius: 12, padding: 14,
    marginBottom: 16, backgroundColor: '#FFF', fontSize: 16,
  },
  button: {
    backgroundColor: '#FF6B35', borderRadius: 12, padding: 16,
    alignItems: 'center', marginTop: 8,
  },
  buttonText: {color: '#FFF', fontSize: 18, fontWeight: 'bold'},
  link: {textAlign: 'center', color: '#FF6B35', marginTop: 20, fontSize: 15},
});

export default LoginScreen;
