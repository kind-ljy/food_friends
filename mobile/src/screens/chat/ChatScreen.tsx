import React, {useState, useEffect, useRef} from 'react';
import {View, Text, TextInput, TouchableOpacity, FlatList, StyleSheet, KeyboardAvoidingView, Platform} from 'react-native';
import {Message} from '../../types';
import {useAuth} from '../../store/AuthContext';
import * as api from '../../api';

const ChatScreen = ({route}: any) => {
  const {conversationId} = route.params;
  const {user} = useAuth();
  const [messages, setMessages] = useState<Message[]>([]);
  const [input, setInput] = useState('');
  const flatListRef = useRef<FlatList>(null);

  useEffect(() => {
    loadMessages();
    const interval = setInterval(loadMessages, 3000);
    return () => clearInterval(interval);
  }, [conversationId]);

  const loadMessages = async () => {
    try {
      const res = await api.getMessages(conversationId);
      if (res.data) {
        setMessages((res.data as Message[]).reverse());
      }
    } catch {}
  };

  const handleSend = async () => {
    if (!input.trim()) return;
    try {
      await api.sendMessage(conversationId, input.trim());
      setInput('');
      loadMessages();
    } catch {}
  };

  const renderMessage = ({item}: {item: Message}) => {
    const isMe = item.sender_id === user?.id;
    return (
      <View style={[styles.msgRow, isMe && styles.msgRowMe]}>
        {!isMe && <Text style={styles.senderName}>{item.sender?.nickname || '用户'}</Text>}
        <View style={[styles.bubble, isMe ? styles.bubbleMe : styles.bubbleOther]}>
          <Text style={[styles.msgText, isMe && styles.msgTextMe]}>{item.content}</Text>
        </View>
        <Text style={styles.time}>{new Date(item.created_at).toLocaleTimeString()}</Text>
      </View>
    );
  };

  return (
    <KeyboardAvoidingView style={styles.container} behavior={Platform.OS === 'ios' ? 'padding' : undefined} keyboardVerticalOffset={90}>
      <FlatList
        ref={flatListRef}
        data={messages}
        keyExtractor={item => String(item.id)}
        renderItem={renderMessage}
        contentContainerStyle={styles.list}
        onContentSizeChange={() => flatListRef.current?.scrollToEnd()}
      />
      <View style={styles.inputRow}>
        <TextInput
          style={styles.input}
          value={input}
          onChangeText={setInput}
          placeholder="说点什么..."
          multiline
        />
        <TouchableOpacity style={styles.sendBtn} onPress={handleSend}>
          <Text style={styles.sendText}>发送</Text>
        </TouchableOpacity>
      </View>
    </KeyboardAvoidingView>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, backgroundColor: '#F5F5F5'},
  list: {padding: 12, paddingBottom: 8},
  msgRow: {marginBottom: 12},
  msgRowMe: {alignItems: 'flex-end'},
  senderName: {fontSize: 12, color: '#999', marginBottom: 2, marginLeft: 4},
  bubble: {maxWidth: '75%', padding: 10, borderRadius: 16},
  bubbleMe: {backgroundColor: '#FF6B35', borderBottomRightRadius: 4},
  bubbleOther: {backgroundColor: '#FFF', borderBottomLeftRadius: 4},
  msgText: {fontSize: 15, color: '#333'},
  msgTextMe: {color: '#FFF'},
  time: {fontSize: 11, color: '#CCC', marginTop: 2, marginHorizontal: 4},
  inputRow: {flexDirection: 'row', padding: 8, backgroundColor: '#FFF', borderTopWidth: 0.5, borderTopColor: '#EEE', alignItems: 'flex-end'},
  input: {flex: 1, borderWidth: 1, borderColor: '#DDD', borderRadius: 20, paddingHorizontal: 14, paddingVertical: 8, maxHeight: 100, fontSize: 15},
  sendBtn: {backgroundColor: '#FF6B35', borderRadius: 20, paddingHorizontal: 18, paddingVertical: 10, marginLeft: 8},
  sendText: {color: '#FFF', fontWeight: 'bold'},
});

export default ChatScreen;
