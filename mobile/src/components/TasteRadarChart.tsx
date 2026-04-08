import React from 'react';
import {View, Text, StyleSheet} from 'react-native';
import {FoodPreference} from '../types';

interface Props {
  preference: FoodPreference | null;
  size?: number;
}

// 口味雷达图组件 - 用SVG风格的多边形展示偏好
const TasteRadarChart = ({preference, size = 200}: Props) => {
  if (!preference) {
    return (
      <View style={[styles.container, {width: size, height: size}]}>
        <Text style={styles.emptyText}>暂无偏好数据</Text>
      </View>
    );
  }

  // 计算各维度分数 (0-1)
  const dimensions = [
    {label: '菜系广度', score: Math.min(preference.cuisine_types?.length || 0, 10) / 10},
    {label: '辣度', score: (preference.spicy_level || 0) / 4},
    {label: '预算', score: preference.budget_max ? Math.min(preference.budget_max, 500) / 500 : 0.5},
    {label: '饮食多样', score: preference.dietary_restrictions?.length > 0 && preference.dietary_restrictions[0] !== '无' ? 0.3 : 1.0},
    {label: '社交积极', score: 0.7}, // 后续可接入实际数据
  ];

  const center = size / 2;
  const radius = size * 0.35;

  return (
    <View style={[styles.container, {width: size, height: size}]}>
      {/* 背景圆环 */}
      {[0.2, 0.4, 0.6, 0.8, 1.0].map((r, i) => (
        <View
          key={i}
          style={[
            styles.ring,
            {
              width: radius * 2 * r,
              height: radius * 2 * r,
              borderRadius: radius * r,
              left: center - radius * r,
              top: center - radius * r,
            },
          ]}
        />
      ))}

      {/* 维度标签和分数点 */}
      {dimensions.map((dim, i) => {
        const angle = (Math.PI * 2 * i) / dimensions.length - Math.PI / 2;
        const labelR = radius + 30;
        const dotR = radius * dim.score;

        const labelX = center + labelR * Math.cos(angle) - 30;
        const labelY = center + labelR * Math.sin(angle) - 10;
        const dotX = center + dotR * Math.cos(angle) - 6;
        const dotY = center + dotR * Math.sin(angle) - 6;

        return (
          <React.Fragment key={i}>
            <Text style={[styles.dimLabel, {left: labelX, top: labelY}]}>
              {dim.label}
            </Text>
            <View style={[styles.dot, {left: dotX, top: dotY}]} />
          </React.Fragment>
        );
      })}

      {/* 中心分数 */}
      <View style={[styles.centerScore, {left: center - 25, top: center - 15}]}>
        <Text style={styles.scoreText}>
          {Math.round(dimensions.reduce((a, d) => a + d.score, 0) / dimensions.length * 100)}
        </Text>
        <Text style={styles.scoreLabel}>综合</Text>
      </View>
    </View>
  );
};

const styles = StyleSheet.create({
  container: {position: 'relative', alignSelf: 'center', marginVertical: 16},
  emptyText: {textAlign: 'center', color: '#999', marginTop: 80},
  ring: {position: 'absolute', borderWidth: 1, borderColor: '#E8E8E8'},
  dimLabel: {position: 'absolute', fontSize: 12, color: '#666', width: 60, textAlign: 'center'},
  dot: {position: 'absolute', width: 12, height: 12, borderRadius: 6, backgroundColor: '#FF6B35'},
  centerScore: {position: 'absolute', alignItems: 'center'},
  scoreText: {fontSize: 24, fontWeight: 'bold', color: '#FF6B35'},
  scoreLabel: {fontSize: 11, color: '#999'},
});

export default TasteRadarChart;
