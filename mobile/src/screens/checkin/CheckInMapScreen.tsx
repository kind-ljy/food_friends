import React, {useState, useEffect} from 'react';
import {View, Text, ScrollView, TouchableOpacity, TextInput, StyleSheet, Alert} from 'react-native';
import {CheckIn} from '../../types';
import * as api from '../../api';

const CheckInMapScreen = ({navigation}: any) => {
  const [checkIns, setCheckIns] = useState<CheckIn[]>([]);
  const [showForm, setShowForm] = useState(false);
  const [restaurant, setRestaurant] = useState('');
  const [note, setNote] = useState('');
  const [rating, setRating] = useState(5);

  useEffect(() => {
    loadCheckIns();
  }, []);

  const loadCheckIns = async () => {
    try {
      const res = await api.getMyCheckIns();
      if (res.data) setCheckIns(res.data as CheckIn[]);
    } catch {}
  };

  const handleCheckIn = async () => {
    if (!restaurant) {
      Alert.alert('提示', '请输入餐厅名称');
      return;
    }
    try {
      await api.createCheckIn({restaurant_name: restaurant, note, rating});
      Alert.alert('成功', '打卡成功！+20经验');
      setShowForm(false);
      setRestaurant('');
      setNote('');
      loadCheckIns();
    } catch (err: any) {
      Alert.alert('失败', err?.message || '打卡失败');
    }
  };

  return (
    <ScrollView style={styles.container}>
      <View style={styles.header}>
        <Text style={styles.title}>🗺️ 美食打卡地图</Text>
        <Text style={styles.count}>已打卡 {checkIns.length} 家</Text>
      </View>

      {/* 简易地图展示（打卡点列表） */}
      <View style={styles.mapPlaceholder}>
        <Text style={styles.mapText}>🍽️ 打卡地图</Text>
        <Text style={styles.mapSubtext}>地图功能将在后续版本上线</Text>
        {checkIns.slice(0, 5).map((c, i) => (
          <View key={c.id} style={styles.mapPin}>
            <Text style={styles.pinEmoji}>📍</Text>
            <Text style={styles.pinText}>{c.restaurant_name}</Text>
          </View>
        ))}
      </View>

      <TouchableOpacity style={styles.checkInBtn} onPress={() => setShowForm(!showForm)}>
        <Text style={styles.checkInBtnText}>+ 新打卡</Text>
      </TouchableOpacity>

      {showForm && (
        <View style={styles.form}>
          <TextInput style={styles.input} value={restaurant} onChangeText={setRestaurant} placeholder="餐厅名称 *" />
          <TextInput style={[styles.input, {height: 80}]} value={note} onChangeText={setNote} placeholder="说说感受..." multiline />
          <View style={styles.ratingRow}>
            <Text style={styles.label}>评分：</Text>
            {[1, 2, 3, 4, 5].map(i => (
              <TouchableOpacity key={i} onPress={() => setRating(i)}>
                <Text style={[styles.star, i <= rating && styles.starActive]}>★</Text>
              </TouchableOpacity>
            ))}
          </View>
          <TouchableOpacity style={styles.submitBtn} onPress={handleCheckIn}>
            <Text style={styles.submitText}>提交打卡</Text>
          </TouchableOpacity>
        </View>
      )}

      <Text style={styles.sectionTitle}>打卡记录</Text>
      {checkIns.map(c => (
        <View key={c.id} style={styles.card}>
          <View style={styles.cardHeader}>
            <Text style={styles.cardName}>{c.restaurant_name}</Text>
            <View style={styles.ratingBadge}>
              <Text style={styles.ratingText}>{'★'.repeat(c.rating)}</Text>
            </View>
          </View>
          {c.note ? <Text style={styles.cardNote}>{c.note}</Text> : null}
          <Text style={styles.cardDate}>{new Date(c.created_at).toLocaleDateString()}</Text>
        </View>
      ))}
    </ScrollView>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, backgroundColor: '#F5F5F5'},
  header: {flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', padding: 16, backgroundColor: '#FFF'},
  title: {fontSize: 20, fontWeight: 'bold', color: '#333'},
  count: {fontSize: 14, color: '#FF6B35'},
  mapPlaceholder: {margin: 16, padding: 20, backgroundColor: '#FFF8F0', borderRadius: 16, alignItems: 'center', minHeight: 160},
  mapText: {fontSize: 24, marginBottom: 4},
  mapSubtext: {fontSize: 13, color: '#999', marginBottom: 12},
  mapPin: {flexDirection: 'row', alignItems: 'center', marginTop: 4},
  pinEmoji: {fontSize: 16, marginRight: 6},
  pinText: {fontSize: 14, color: '#666'},
  checkInBtn: {backgroundColor: '#FF6B35', marginHorizontal: 16, borderRadius: 12, padding: 14, alignItems: 'center'},
  checkInBtnText: {color: '#FFF', fontSize: 16, fontWeight: 'bold'},
  form: {margin: 16, padding: 16, backgroundColor: '#FFF', borderRadius: 12},
  input: {borderWidth: 1, borderColor: '#DDD', borderRadius: 10, padding: 12, marginBottom: 12, fontSize: 15},
  ratingRow: {flexDirection: 'row', alignItems: 'center', marginBottom: 12},
  label: {fontSize: 15, color: '#333', marginRight: 8},
  star: {fontSize: 28, color: '#DDD', marginRight: 4},
  starActive: {color: '#FFB800'},
  submitBtn: {backgroundColor: '#4CAF50', borderRadius: 10, padding: 12, alignItems: 'center'},
  submitText: {color: '#FFF', fontSize: 16, fontWeight: 'bold'},
  sectionTitle: {fontSize: 18, fontWeight: 'bold', color: '#333', padding: 16, paddingBottom: 8},
  card: {marginHorizontal: 16, marginBottom: 10, padding: 14, backgroundColor: '#FFF', borderRadius: 10},
  cardHeader: {flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center'},
  cardName: {fontSize: 16, fontWeight: '600', color: '#333'},
  ratingBadge: {backgroundColor: '#FFF8F0', paddingHorizontal: 8, paddingVertical: 2, borderRadius: 8},
  ratingText: {color: '#FFB800', fontSize: 12},
  cardNote: {fontSize: 14, color: '#666', marginTop: 6},
  cardDate: {fontSize: 12, color: '#CCC', marginTop: 6},
});

export default CheckInMapScreen;
