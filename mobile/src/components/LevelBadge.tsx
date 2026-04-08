import React from 'react';
import {View, Text, StyleSheet} from 'react-native';
import {UserLevelResponse} from '../types';

interface Props {
  levelData: UserLevelResponse | null;
}

const LevelBadge = ({levelData}: Props) => {
  if (!levelData) return null;

  const {level, level_name, next_exp} = levelData;
  const progress = next_exp > 0 ? level.experience / next_exp : 0;

  const levelColors: Record<number, string> = {
    1: '#9E9E9E', 2: '#8BC34A', 3: '#4CAF50', 4: '#03A9F4',
    5: '#FF9800', 6: '#FF6B35', 7: '#E91E63', 8: '#9C27B0',
    9: '#FFD700', 10: '#FF1744',
  };

  const color = levelColors[level.level] || '#9E9E9E';

  return (
    <View style={styles.container}>
      <View style={[styles.badge, {borderColor: color}]}>
        <Text style={[styles.levelNum, {color}]}>Lv.{level.level}</Text>
      </View>
      <Text style={[styles.name, {color}]}>{level_name}</Text>

      <View style={styles.progressBg}>
        <View style={[styles.progressFill, {width: `${Math.min(progress * 100, 100)}%`, backgroundColor: color}]} />
      </View>
      <Text style={styles.expText}>{level.experience}/{next_exp} EXP</Text>

      <View style={styles.statsRow}>
        <View style={styles.stat}>
          <Text style={styles.statNum}>{level.total_dinings}</Text>
          <Text style={styles.statLabel}>约饭</Text>
        </View>
        <View style={styles.stat}>
          <Text style={styles.statNum}>{level.total_check_ins}</Text>
          <Text style={styles.statLabel}>打卡</Text>
        </View>
        <View style={styles.stat}>
          <Text style={styles.statNum}>{level.total_reviews}</Text>
          <Text style={styles.statLabel}>评价</Text>
        </View>
      </View>

      {level.avg_punctuality > 0 && (
        <View style={styles.avgRow}>
          <Text style={styles.avgItem}>准时 {level.avg_punctuality.toFixed(1)}★</Text>
          <Text style={styles.avgItem}>有趣 {level.avg_personality.toFixed(1)}★</Text>
          <Text style={styles.avgItem}>合拍 {level.avg_compatibility.toFixed(1)}★</Text>
        </View>
      )}
    </View>
  );
};

const styles = StyleSheet.create({
  container: {alignItems: 'center', padding: 16},
  badge: {width: 64, height: 64, borderRadius: 32, borderWidth: 3, justifyContent: 'center', alignItems: 'center', backgroundColor: '#FFF'},
  levelNum: {fontSize: 18, fontWeight: 'bold'},
  name: {fontSize: 16, fontWeight: '600', marginTop: 8},
  progressBg: {width: '80%', height: 8, backgroundColor: '#E0E0E0', borderRadius: 4, marginTop: 12, overflow: 'hidden'},
  progressFill: {height: '100%', borderRadius: 4},
  expText: {fontSize: 12, color: '#999', marginTop: 4},
  statsRow: {flexDirection: 'row', marginTop: 16, gap: 32},
  stat: {alignItems: 'center'},
  statNum: {fontSize: 20, fontWeight: 'bold', color: '#333'},
  statLabel: {fontSize: 12, color: '#999', marginTop: 2},
  avgRow: {flexDirection: 'row', marginTop: 12, gap: 16},
  avgItem: {fontSize: 13, color: '#666', backgroundColor: '#F5F5F5', paddingHorizontal: 10, paddingVertical: 4, borderRadius: 10},
});

export default LevelBadge;
