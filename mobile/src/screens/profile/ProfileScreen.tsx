import React, {useState, useCallback} from 'react';
import {View, Text, TouchableOpacity, ScrollView, StyleSheet} from 'react-native';
import {useFocusEffect} from '@react-navigation/native';
import {useAuth} from '../../store/AuthContext';
import {FoodPreference, UserLevelResponse} from '../../types';
import TasteRadarChart from '../../components/TasteRadarChart';
import LevelBadge from '../../components/LevelBadge';
import * as api from '../../api';

const ProfileScreen = ({navigation}: any) => {
  const {user, signOut} = useAuth();
  const [prefs, setPrefs] = useState<FoodPreference | null>(null);
  const [levelData, setLevelData] = useState<UserLevelResponse | null>(null);

  useFocusEffect(
    useCallback(() => {
      loadData();
    }, []),
  );

  const loadData = async () => {
    try {
      const [prefRes, levelRes] = await Promise.all([api.getPreferences(), api.getMyLevel()]);
      if (prefRes.data) setPrefs(prefRes.data);
      if (levelRes.data) setLevelData(levelRes.data as UserLevelResponse);
    } catch {}
  };

  return (
    <ScrollView style={styles.container}>
      <View style={styles.header}>
        <View style={styles.avatar}>
          <Text style={styles.avatarText}>{user?.nickname?.[0] || '?'}</Text>
        </View>
        <Text style={styles.nickname}>{user?.nickname || user?.username}</Text>
        <Text style={styles.bio}>{user?.bio || '还没有简介'}</Text>
      </View>

      {/* 饭搭子等级 */}
      <View style={styles.section}>
        <Text style={styles.sectionTitle}>饭搭子等级</Text>
        <LevelBadge levelData={levelData} />
      </View>

      {/* 口味雷达图 */}
      <View style={styles.section}>
        <Text style={styles.sectionTitle}>口味雷达图</Text>
        <TasteRadarChart preference={prefs} size={220} />
      </View>

      {/* 菜单 */}
      <View style={styles.menu}>
        <TouchableOpacity style={styles.menuItem} onPress={() => navigation.navigate('Preferences')}>
          <Text style={styles.menuIcon}>🍽️</Text>
          <Text style={styles.menuText}>口味偏好设置</Text>
          <Text style={styles.menuArrow}>›</Text>
        </TouchableOpacity>
        <TouchableOpacity style={styles.menuItem}>
          <Text style={styles.menuIcon}>📝</Text>
          <Text style={styles.menuText}>我发布的</Text>
          <Text style={styles.menuArrow}>›</Text>
        </TouchableOpacity>
        <TouchableOpacity style={styles.menuItem}>
          <Text style={styles.menuIcon}>🙋</Text>
          <Text style={styles.menuText}>我参加的</Text>
          <Text style={styles.menuArrow}>›</Text>
        </TouchableOpacity>
        <TouchableOpacity style={styles.menuItem}>
          <Text style={styles.menuIcon}>⭐</Text>
          <Text style={styles.menuText}>我的评价</Text>
          <Text style={styles.menuArrow}>›</Text>
        </TouchableOpacity>
      </View>

      <TouchableOpacity style={styles.logoutBtn} onPress={signOut}>
        <Text style={styles.logoutText}>退出登录</Text>
      </TouchableOpacity>
    </ScrollView>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, backgroundColor: '#F5F5F5'},
  header: {
    backgroundColor: '#FF6B35', padding: 30, alignItems: 'center',
    borderBottomLeftRadius: 24, borderBottomRightRadius: 24,
  },
  avatar: {
    width: 72, height: 72, borderRadius: 36, backgroundColor: 'rgba(255,255,255,0.3)',
    justifyContent: 'center', alignItems: 'center', marginBottom: 12,
  },
  avatarText: {fontSize: 28, color: '#FFF', fontWeight: 'bold'},
  nickname: {fontSize: 20, fontWeight: 'bold', color: '#FFF'},
  bio: {fontSize: 14, color: 'rgba(255,255,255,0.8)', marginTop: 4},
  section: {backgroundColor: '#FFF', marginTop: 12, marginHorizontal: 16, borderRadius: 12, padding: 16},
  sectionTitle: {fontSize: 17, fontWeight: 'bold', color: '#333', marginBottom: 8},
  menu: {backgroundColor: '#FFF', marginTop: 12, marginHorizontal: 16, borderRadius: 12},
  menuItem: {
    flexDirection: 'row', alignItems: 'center', padding: 16,
    borderBottomWidth: 0.5, borderBottomColor: '#EEE',
  },
  menuIcon: {fontSize: 20, marginRight: 12},
  menuText: {flex: 1, fontSize: 16, color: '#333'},
  menuArrow: {fontSize: 20, color: '#CCC'},
  logoutBtn: {
    marginHorizontal: 16, marginTop: 24, marginBottom: 40, padding: 14, borderRadius: 12,
    borderWidth: 1, borderColor: '#FF6B35', alignItems: 'center',
  },
  logoutText: {color: '#FF6B35', fontSize: 16},
});

export default ProfileScreen;
