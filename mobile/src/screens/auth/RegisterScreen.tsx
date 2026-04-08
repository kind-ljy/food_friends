import React, {useState} from 'react';
import {View, Text, TextInput, TouchableOpacity, StyleSheet, Alert} from 'react-native';
import {useAuth} from '../../store/AuthContext';

const RegisterScreen = ({navigation}: any) => {
  const {signUp} = useAuth();
  const [username, setUsername] = useState('');
  const [nickname, setNickname] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [loading, setLoading] = useState(false);

  const handleRegister = async () => {
    if (!username || !password) {
      Alert.alert('提示', '请填写用户名和密码');
      return;
    }
    if (password.length < 6) {
      Alert.alert('提示', '密码至少6位');
      return;
    }
    if (password !== confirmPassword) {
      Alert.alert('提示', '两次密码不一致');
      return;
    }
    setLoading(true);
    try {
      await signUp(username, password, nickname || undefined);
    } catch (err: any) {
      Alert.alert('注册失败', err?.message || '请稍后重试');
    } finally {
      setLoading(false);
    }
  };

  return (
    <View style={styles.container}>
      <Text style={styles.title}>创建账号</Text>

      <TextInput style={styles.input} placeholder="用户名（至少3位）" value={username} onChangeText={setUsername} autoCapitalize="none" />
      <TextInput style={styles.input} placeholder="昵称（选填）" value={nickname} onChangeText={setNickname} />
      <TextInput style={styles.input} placeholder="密码（至少6位）" value={password} onChangeText={setPassword} secureTextEntry />
      <TextInput style={styles.input} placeholder="确认密码" value={confirmPassword} onChangeText={setConfirmPassword} secureTextEntry />

      <TouchableOpacity style={styles.button} onPress={handleRegister} disabled={loading}>
        <Text style={styles.buttonText}>{loading ? '注册中...' : '注册'}</Text>
      </TouchableOpacity>

      <TouchableOpacity onPress={() => navigation.goBack()}>
        <Text style={styles.link}>已有账号？去登录</Text>
      </TouchableOpacity>
    </View>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, justifyContent: 'center', padding: 24, backgroundColor: '#FFF8F0'},
  title: {fontSize: 28, fontWeight: 'bold', textAlign: 'center', color: '#FF6B35', marginBottom: 32},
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

export default RegisterScreen;
