import React, {useState} from 'react';
import {View, Text, TextInput, TouchableOpacity, ScrollView, StyleSheet, Alert} from 'react-native';
import {CUISINE_TYPES} from '../../types';
import * as api from '../../api';

const CreatePostScreen = ({navigation}: any) => {
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [cuisineType, setCuisineType] = useState('');
  const [locationName, setLocationName] = useState('');
  const [maxPeople, setMaxPeople] = useState('4');
  const [loading, setLoading] = useState(false);

  const handleCreate = async () => {
    if (!title || !cuisineType) {
      Alert.alert('提示', '请填写标题和选择菜系');
      return;
    }

    setLoading(true);
    try {
      const diningTime = new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString();
      await api.createPost({
        title,
        description,
        cuisine_type: cuisineType,
        location_name: locationName,
        dining_time: diningTime,
        max_people: parseInt(maxPeople, 10) || 4,
      });
      Alert.alert('成功', '发布成功');
      navigation.goBack();
    } catch (err: any) {
      Alert.alert('失败', err?.message || '发布失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <ScrollView style={styles.container}>
      <Text style={styles.label}>标题 *</Text>
      <TextInput style={styles.input} value={title} onChangeText={setTitle} placeholder="一句话描述你的约饭" maxLength={100} />

      <Text style={styles.label}>描述</Text>
      <TextInput style={[styles.input, styles.multiline]} value={description} onChangeText={setDescription} placeholder="详细说说..." multiline maxLength={500} />

      <Text style={styles.label}>菜系 *</Text>
      <View style={styles.tagContainer}>
        {CUISINE_TYPES.map(c => (
          <TouchableOpacity
            key={c}
            style={[styles.tag, cuisineType === c && styles.tagSelected]}
            onPress={() => setCuisineType(c)}>
            <Text style={[styles.tagText, cuisineType === c && styles.tagTextSelected]}>{c}</Text>
          </TouchableOpacity>
        ))}
      </View>

      <Text style={styles.label}>地点</Text>
      <TextInput style={styles.input} value={locationName} onChangeText={setLocationName} placeholder="餐厅名称或地址" />

      <Text style={styles.label}>人数上限</Text>
      <TextInput style={styles.input} value={maxPeople} onChangeText={setMaxPeople} keyboardType="number-pad" />

      <TouchableOpacity style={styles.button} onPress={handleCreate} disabled={loading}>
        <Text style={styles.buttonText}>{loading ? '发布中...' : '发布约饭'}</Text>
      </TouchableOpacity>
    </ScrollView>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, backgroundColor: '#FFF', padding: 16},
  label: {fontSize: 16, fontWeight: '600', color: '#333', marginTop: 16, marginBottom: 8},
  input: {
    borderWidth: 1, borderColor: '#DDD', borderRadius: 10, padding: 12,
    fontSize: 15, backgroundColor: '#FAFAFA',
  },
  multiline: {height: 100, textAlignVertical: 'top'},
  tagContainer: {flexDirection: 'row', flexWrap: 'wrap', gap: 8},
  tag: {
    paddingHorizontal: 14, paddingVertical: 8, borderRadius: 20,
    backgroundColor: '#F0F0F0', borderWidth: 1, borderColor: '#E0E0E0',
  },
  tagSelected: {backgroundColor: '#FFF0E8', borderColor: '#FF6B35'},
  tagText: {fontSize: 14, color: '#666'},
  tagTextSelected: {color: '#FF6B35', fontWeight: '600'},
  button: {
    backgroundColor: '#FF6B35', borderRadius: 12, padding: 16,
    alignItems: 'center', marginTop: 24, marginBottom: 40,
  },
  buttonText: {color: '#FFF', fontSize: 18, fontWeight: 'bold'},
});

export default CreatePostScreen;
