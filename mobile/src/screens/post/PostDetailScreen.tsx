import React, {useState, useEffect} from 'react';
import {View, Text, ScrollView, TouchableOpacity, StyleSheet, Alert} from 'react-native';
import {Post, PostParticipant} from '../../types';
import {useAuth} from '../../store/AuthContext';
import * as api from '../../api';

const PostDetailScreen = ({route, navigation}: any) => {
  const {postId} = route.params;
  const {user} = useAuth();
  const [post, setPost] = useState<Post | null>(null);
  const [participants, setParticipants] = useState<PostParticipant[]>([]);

  useEffect(() => {
    loadPost();
  }, [postId]);

  const loadPost = async () => {
    try {
      const res = await api.getPost(postId);
      if (res.data) {
        setPost(res.data.post);
        setParticipants(res.data.participants || []);
      }
    } catch {}
  };

  const handleJoin = async () => {
    try {
      await api.joinPost(postId);
      Alert.alert('成功', '报名成功，等待作者确认');
      loadPost();
    } catch (err: any) {
      Alert.alert('失败', err?.message || '报名失败');
    }
  };

  const handleParticipant = async (uid: number, accept: boolean) => {
    try {
      await api.handleParticipant(postId, uid, accept);
      loadPost();
    } catch (err: any) {
      Alert.alert('失败', err?.message || '操作失败');
    }
  };

  if (!post) {
    return <View style={styles.container}><Text>加载中...</Text></View>;
  }

  const isAuthor = user?.id === post.author_id;
  const hasJoined = participants.some(p => p.user_id === user?.id);

  return (
    <ScrollView style={styles.container}>
      <View style={styles.header}>
        <View style={styles.cuisineTag}>
          <Text style={styles.cuisineText}>{post.cuisine_type}</Text>
        </View>
        <Text style={styles.status}>{post.status}</Text>
      </View>

      <Text style={styles.title}>{post.title}</Text>
      {post.description ? <Text style={styles.desc}>{post.description}</Text> : null}

      <View style={styles.infoRow}>
        <Text style={styles.infoLabel}>📍 地点</Text>
        <Text style={styles.infoValue}>{post.location_name || '待定'}</Text>
      </View>
      <View style={styles.infoRow}>
        <Text style={styles.infoLabel}>🕐 时间</Text>
        <Text style={styles.infoValue}>{new Date(post.dining_time).toLocaleString()}</Text>
      </View>
      <View style={styles.infoRow}>
        <Text style={styles.infoLabel}>👥 人数</Text>
        <Text style={styles.infoValue}>{post.current_people}/{post.max_people}</Text>
      </View>

      <Text style={styles.sectionTitle}>参与者</Text>
      {participants.map(p => (
        <View key={p.id} style={styles.participantRow}>
          <Text style={styles.participantName}>
            {p.user?.nickname || `用户${p.user_id}`}
          </Text>
          <Text style={[styles.participantStatus, p.status === 'accepted' && styles.accepted]}>
            {p.status === 'accepted' ? '已确认' : p.status === 'pending' ? '待确认' : '已拒绝'}
          </Text>
          {isAuthor && p.status === 'pending' && (
            <View style={styles.actions}>
              <TouchableOpacity style={styles.acceptBtn} onPress={() => handleParticipant(p.user_id, true)}>
                <Text style={styles.actionText}>接受</Text>
              </TouchableOpacity>
              <TouchableOpacity style={styles.rejectBtn} onPress={() => handleParticipant(p.user_id, false)}>
                <Text style={styles.actionText}>拒绝</Text>
              </TouchableOpacity>
            </View>
          )}
        </View>
      ))}

      {!isAuthor && !hasJoined && post.status === 'open' && (
        <TouchableOpacity style={styles.joinBtn} onPress={handleJoin}>
          <Text style={styles.joinText}>我要参加</Text>
        </TouchableOpacity>
      )}
    </ScrollView>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, backgroundColor: '#FFF', padding: 16},
  header: {flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', marginBottom: 12},
  cuisineTag: {backgroundColor: '#FFF0E8', paddingHorizontal: 12, paddingVertical: 6, borderRadius: 12},
  cuisineText: {color: '#FF6B35', fontWeight: '600'},
  status: {color: '#999', fontSize: 14},
  title: {fontSize: 22, fontWeight: 'bold', color: '#333', marginBottom: 8},
  desc: {fontSize: 15, color: '#666', marginBottom: 16, lineHeight: 22},
  infoRow: {flexDirection: 'row', paddingVertical: 10, borderBottomWidth: 0.5, borderBottomColor: '#EEE'},
  infoLabel: {width: 80, fontSize: 15, color: '#999'},
  infoValue: {flex: 1, fontSize: 15, color: '#333'},
  sectionTitle: {fontSize: 18, fontWeight: 'bold', color: '#333', marginTop: 20, marginBottom: 12},
  participantRow: {
    flexDirection: 'row', alignItems: 'center', paddingVertical: 10,
    borderBottomWidth: 0.5, borderBottomColor: '#EEE',
  },
  participantName: {flex: 1, fontSize: 15, color: '#333'},
  participantStatus: {fontSize: 13, color: '#999', marginRight: 8},
  accepted: {color: '#4CAF50'},
  actions: {flexDirection: 'row', gap: 8},
  acceptBtn: {backgroundColor: '#4CAF50', paddingHorizontal: 12, paddingVertical: 6, borderRadius: 8},
  rejectBtn: {backgroundColor: '#F44336', paddingHorizontal: 12, paddingVertical: 6, borderRadius: 8},
  actionText: {color: '#FFF', fontSize: 13},
  joinBtn: {
    backgroundColor: '#FF6B35', borderRadius: 12, padding: 16,
    alignItems: 'center', marginTop: 24, marginBottom: 40,
  },
  joinText: {color: '#FFF', fontSize: 18, fontWeight: 'bold'},
});

export default PostDetailScreen;
