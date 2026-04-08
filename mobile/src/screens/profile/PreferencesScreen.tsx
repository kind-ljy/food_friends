import React, {useState, useEffect} from 'react';
import {View, Text, TouchableOpacity, ScrollView, StyleSheet, Alert} from 'react-native';
import {CUISINE_TYPES, SPICY_LEVELS, DIETARY_RESTRICTIONS, FoodPreference} from '../../types';
import * as api from '../../api';

const PreferencesScreen = ({navigation}: any) => {
  const [cuisines, setCuisines] = useState<string[]>([]);
  const [spicy, setSpicy] = useState(0);
  const [dietary, setDietary] = useState<string[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    loadPrefs();
  }, []);

  const loadPrefs = async () => {
    try {
      const res = await api.getPreferences();
      if (res.data) {
        setCuisines(res.data.cuisine_types || []);
        setSpicy(res.data.spicy_level || 0);
        setDietary(res.data.dietary_restrictions || []);
      }
    } catch {}
  };

  const toggleCuisine = (c: string) => {
    setCuisines(prev => prev.includes(c) ? prev.filter(x => x !== c) : [...prev, c]);
  };

  const toggleDietary = (d: string) => {
    setDietary(prev => prev.includes(d) ? prev.filter(x => x !== d) : [...prev, d]);
  };

  const handleSave = async () => {
    if (cuisines.length === 0) {
      Alert.alert('提示', '请至少选择一种菜系');
      return;
    }
    setLoading(true);
    try {
      await api.updatePreferences({
        cuisine_types: cuisines,
        spicy_level: spicy,
        dietary_restrictions: dietary.length > 0 ? dietary : ['无'],
        budget_min: 0,
        budget_max: 0,
      });
      Alert.alert('成功', '偏好已保存');
      navigation.goBack();
    } catch (err: any) {
      Alert.alert('失败', err?.message || '保存失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <ScrollView style={styles.container}>
      <Text style={styles.sectionTitle}>喜欢的菜系（多选）</Text>
      <View style={styles.tagContainer}>
        {CUISINE_TYPES.map(c => (
          <TouchableOpacity
            key={c}
            style={[styles.tag, cuisines.includes(c) && styles.tagSelected]}
            onPress={() => toggleCuisine(c)}>
            <Text style={[styles.tagText, cuisines.includes(c) && styles.tagTextSelected]}>{c}</Text>
          </TouchableOpacity>
        ))}
      </View>

      <Text style={styles.sectionTitle}>辣度偏好</Text>
      <View style={styles.spicyContainer}>
        {SPICY_LEVELS.map(l => (
          <TouchableOpacity
            key={l.value}
            style={[styles.spicyBtn, spicy === l.value && styles.spicySelected]}
            onPress={() => setSpicy(l.value)}>
            <Text style={[styles.spicyText, spicy === l.value && styles.spicyTextSelected]}>{l.label}</Text>
          </TouchableOpacity>
        ))}
      </View>

      <Text style={styles.sectionTitle}>饮食限制（多选）</Text>
      <View style={styles.tagContainer}>
        {DIETARY_RESTRICTIONS.map(d => (
          <TouchableOpacity
            key={d}
            style={[styles.tag, dietary.includes(d) && styles.tagSelected]}
            onPress={() => toggleDietary(d)}>
            <Text style={[styles.tagText, dietary.includes(d) && styles.tagTextSelected]}>{d}</Text>
          </TouchableOpacity>
        ))}
      </View>

      <TouchableOpacity style={styles.saveBtn} onPress={handleSave} disabled={loading}>
        <Text style={styles.saveText}>{loading ? '保存中...' : '保存偏好'}</Text>
      </TouchableOpacity>
    </ScrollView>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, backgroundColor: '#FFF', padding: 16},
  sectionTitle: {fontSize: 17, fontWeight: 'bold', color: '#333', marginTop: 20, marginBottom: 12},
  tagContainer: {flexDirection: 'row', flexWrap: 'wrap', gap: 8},
  tag: {
    paddingHorizontal: 14, paddingVertical: 8, borderRadius: 20,
    backgroundColor: '#F0F0F0', borderWidth: 1, borderColor: '#E0E0E0',
  },
  tagSelected: {backgroundColor: '#FFF0E8', borderColor: '#FF6B35'},
  tagText: {fontSize: 14, color: '#666'},
  tagTextSelected: {color: '#FF6B35', fontWeight: '600'},
  spicyContainer: {flexDirection: 'row', gap: 8},
  spicyBtn: {
    flex: 1, paddingVertical: 10, borderRadius: 10, backgroundColor: '#F0F0F0',
    alignItems: 'center', borderWidth: 1, borderColor: '#E0E0E0',
  },
  spicySelected: {backgroundColor: '#FFF0E8', borderColor: '#FF6B35'},
  spicyText: {fontSize: 13, color: '#666'},
  spicyTextSelected: {color: '#FF6B35', fontWeight: '600'},
  saveBtn: {
    backgroundColor: '#FF6B35', borderRadius: 12, padding: 16,
    alignItems: 'center', marginTop: 30, marginBottom: 40,
  },
  saveText: {color: '#FFF', fontSize: 18, fontWeight: 'bold'},
});

export default PreferencesScreen;
