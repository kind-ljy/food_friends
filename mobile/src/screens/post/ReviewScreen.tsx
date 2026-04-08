import React, {useState} from 'react';
import {View, Text, TouchableOpacity, TextInput, ScrollView, StyleSheet, Alert} from 'react-native';
import * as api from '../../api';

const ReviewScreen = ({route, navigation}: any) => {
  const {postId, revieweeId, revieweeName} = route.params;
  const [punctuality, setPunctuality] = useState(5);
  const [personality, setPersonality] = useState(5);
  const [compatibility, setCompatibility] = useState(5);
  const [comment, setComment] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async () => {
    setLoading(true);
    try {
      await api.createReview({
        post_id: postId,
        reviewee_id: revieweeId,
        punctuality,
        personality,
        compatibility,
        comment,
      });
      Alert.alert('成功', '评价已提交');
      navigation.goBack();
    } catch (err: any) {
      Alert.alert('失败', err?.message || '提交失败');
    } finally {
      setLoading(false);
    }
  };

  const StarRow = ({label, value, onChange}: {label: string; value: number; onChange: (v: number) => void}) => (
    <View style={styles.starRow}>
      <Text style={styles.label}>{label}</Text>
      <View style={styles.stars}>
        {[1, 2, 3, 4, 5].map(i => (
          <TouchableOpacity key={i} onPress={() => onChange(i)}>
            <Text style={[styles.star, i <= value && styles.starActive]}>★</Text>
          </TouchableOpacity>
        ))}
      </View>
    </View>
  );

  return (
    <ScrollView style={styles.container}>
      <Text style={styles.title}>评价 {revieweeName || '饭搭子'}</Text>

      <StarRow label="准时" value={punctuality} onChange={setPunctuality} />
      <StarRow label="有趣" value={personality} onChange={setPersonality} />
      <StarRow label="合拍" value={compatibility} onChange={setCompatibility} />

      <Text style={styles.label}>评价留言</Text>
      <TextInput
        style={styles.commentInput}
        value={comment}
        onChangeText={setComment}
        placeholder="说说你的约饭体验..."
        multiline
        maxLength={500}
      />

      <TouchableOpacity style={styles.button} onPress={handleSubmit} disabled={loading}>
        <Text style={styles.buttonText}>{loading ? '提交中...' : '提交评价'}</Text>
      </TouchableOpacity>
    </ScrollView>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, backgroundColor: '#FFF', padding: 16},
  title: {fontSize: 22, fontWeight: 'bold', color: '#333', marginBottom: 20},
  starRow: {flexDirection: 'row', alignItems: 'center', marginBottom: 16},
  label: {fontSize: 16, fontWeight: '600', color: '#333', width: 60, marginTop: 12, marginBottom: 8},
  stars: {flexDirection: 'row', gap: 8},
  star: {fontSize: 30, color: '#DDD'},
  starActive: {color: '#FFB800'},
  commentInput: {borderWidth: 1, borderColor: '#DDD', borderRadius: 10, padding: 12, height: 100, textAlignVertical: 'top', fontSize: 15},
  button: {backgroundColor: '#FF6B35', borderRadius: 12, padding: 16, alignItems: 'center', marginTop: 24, marginBottom: 40},
  buttonText: {color: '#FFF', fontSize: 18, fontWeight: 'bold'},
});

export default ReviewScreen;
