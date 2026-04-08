import React, {useState, useEffect} from 'react';
import {View, Text, TouchableOpacity, StyleSheet, Dimensions} from 'react-native';
import {UserRecommendation} from '../../types';
import * as api from '../../api';

const {width} = Dimensions.get('window');

const RecommendScreen = ({navigation}: any) => {
  const [recommendations, setRecommendations] = useState<UserRecommendation[]>([]);
  const [currentIndex, setCurrentIndex] = useState(0);

  useEffect(() => {
    loadRecommendations();
  }, []);

  const loadRecommendations = async () => {
    try {
      const res = await api.getDailyRecommendations(10);
      if (res.data) setRecommendations(res.data as UserRecommendation[]);
    } catch {}
  };

  const handleAction = async (status: 'liked' | 'passed') => {
    if (currentIndex >= recommendations.length) return;

    try {
      // 如果有 rec ID 可以调用后端，这里简单切换下一个
      setCurrentIndex(prev => prev + 1);

      if (status === 'liked') {
        const rec = recommendations[currentIndex];
        // 可以弹出发起约饭的选项
      }
    } catch {}
  };

  const current = recommendations[currentIndex];

  if (!current) {
    return (
      <View style={styles.container}>
        <View style={styles.emptyCard}>
          <Text style={styles.emptyEmoji}>🍽️</Text>
          <Text style={styles.emptyTitle}>今日推荐已看完</Text>
          <Text style={styles.emptySubtext}>明天再来发现新的饭搭子吧！</Text>
          <TouchableOpacity style={styles.refreshBtn} onPress={() => { setCurrentIndex(0); loadRecommendations(); }}>
            <Text style={styles.refreshText}>刷新推荐</Text>
          </TouchableOpacity>
        </View>
      </View>
    );
  }

  const matchPercent = Math.round(current.score * 100);

  return (
    <View style={styles.container}>
      <View style={styles.card}>
        <View style={styles.avatarContainer}>
          <View style={styles.avatar}>
            <Text style={styles.avatarText}>{current.user.nickname?.[0] || '?'}</Text>
          </View>
          <View style={styles.matchBadge}>
            <Text style={styles.matchText}>{matchPercent}%</Text>
          </View>
        </View>

        <Text style={styles.nickname}>{current.user.nickname}</Text>
        <Text style={styles.reason}>{current.reason}</Text>

        {current.level && (
          <View style={styles.levelRow}>
            <Text style={styles.levelBadge}>Lv.{current.level.level}</Text>
            <Text style={styles.levelName}></Text>
          </View>
        )}

        {current.preference && (
          <View style={styles.prefSection}>
            <Text style={styles.prefTitle}>口味偏好</Text>
            <View style={styles.tagRow}>
              {current.preference.cuisine_types?.map(c => (
                <View key={c} style={styles.tag}><Text style={styles.tagText}>{c}</Text></View>
              ))}
            </View>
          </View>
        )}

        {current.user.bio ? <Text style={styles.bio}>{current.user.bio}</Text> : null}

        <View style={styles.scoreBar}>
          <View style={[styles.scoreFill, {width: `${matchPercent}%`}]} />
        </View>
        <Text style={styles.scoreLabel}>口味匹配度 {matchPercent}%</Text>
      </View>

      <View style={styles.actions}>
        <TouchableOpacity style={styles.passBtn} onPress={() => handleAction('passed')}>
          <Text style={styles.passBtnText}>跳过</Text>
        </TouchableOpacity>
        <TouchableOpacity style={styles.likeBtn} onPress={() => handleAction('liked')}>
          <Text style={styles.likeBtnText}>约饭</Text>
        </TouchableOpacity>
      </View>

      <Text style={styles.counter}>{currentIndex + 1} / {recommendations.length}</Text>
    </View>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, backgroundColor: '#F5F5F5', justifyContent: 'center', alignItems: 'center', padding: 16},
  card: {
    width: width - 48, backgroundColor: '#FFF', borderRadius: 20, padding: 24,
    alignItems: 'center', shadowColor: '#000', shadowOpacity: 0.1,
    shadowOffset: {width: 0, height: 4}, shadowRadius: 16, elevation: 4,
  },
  avatarContainer: {position: 'relative', marginBottom: 12},
  avatar: {
    width: 80, height: 80, borderRadius: 40, backgroundColor: '#FF6B35',
    justifyContent: 'center', alignItems: 'center',
  },
  avatarText: {fontSize: 32, color: '#FFF', fontWeight: 'bold'},
  matchBadge: {
    position: 'absolute', right: -10, bottom: -5, backgroundColor: '#4CAF50',
    paddingHorizontal: 8, paddingVertical: 2, borderRadius: 10,
  },
  matchText: {color: '#FFF', fontSize: 12, fontWeight: 'bold'},
  nickname: {fontSize: 22, fontWeight: 'bold', color: '#333', marginBottom: 4},
  reason: {fontSize: 15, color: '#FF6B35', marginBottom: 12},
  levelRow: {flexDirection: 'row', alignItems: 'center', gap: 6, marginBottom: 12},
  levelBadge: {fontSize: 13, color: '#FFF', backgroundColor: '#FF9800', paddingHorizontal: 8, paddingVertical: 2, borderRadius: 8},
  levelName: {fontSize: 13, color: '#999'},
  prefSection: {width: '100%', marginBottom: 12},
  prefTitle: {fontSize: 13, color: '#999', marginBottom: 6},
  tagRow: {flexDirection: 'row', flexWrap: 'wrap', gap: 6},
  tag: {backgroundColor: '#FFF0E8', paddingHorizontal: 10, paddingVertical: 4, borderRadius: 12},
  tagText: {fontSize: 13, color: '#FF6B35'},
  bio: {fontSize: 14, color: '#666', textAlign: 'center', marginBottom: 12},
  scoreBar: {width: '100%', height: 6, backgroundColor: '#E0E0E0', borderRadius: 3, overflow: 'hidden', marginTop: 8},
  scoreFill: {height: '100%', backgroundColor: '#4CAF50', borderRadius: 3},
  scoreLabel: {fontSize: 12, color: '#999', marginTop: 4},
  actions: {flexDirection: 'row', gap: 24, marginTop: 24},
  passBtn: {width: 80, height: 80, borderRadius: 40, backgroundColor: '#EEE', justifyContent: 'center', alignItems: 'center'},
  passBtnText: {fontSize: 16, color: '#999'},
  likeBtn: {width: 80, height: 80, borderRadius: 40, backgroundColor: '#FF6B35', justifyContent: 'center', alignItems: 'center'},
  likeBtnText: {fontSize: 16, color: '#FFF', fontWeight: 'bold'},
  counter: {fontSize: 13, color: '#CCC', marginTop: 16},
  emptyCard: {alignItems: 'center', padding: 40},
  emptyEmoji: {fontSize: 60, marginBottom: 16},
  emptyTitle: {fontSize: 20, fontWeight: 'bold', color: '#333', marginBottom: 8},
  emptySubtext: {fontSize: 14, color: '#999', marginBottom: 20},
  refreshBtn: {backgroundColor: '#FF6B35', paddingHorizontal: 24, paddingVertical: 12, borderRadius: 12},
  refreshText: {color: '#FFF', fontSize: 16, fontWeight: 'bold'},
});

export default RecommendScreen;
