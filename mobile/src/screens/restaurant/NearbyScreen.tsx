import React, {useState, useEffect} from 'react';
import {View, Text, FlatList, TouchableOpacity, StyleSheet, TextInput} from 'react-native';
import {NearbyRestaurantResult, CUISINE_TYPES} from '../../types';
import * as api from '../../api';

const NearbyScreen = ({navigation}: any) => {
  const [restaurants, setRestaurants] = useState<NearbyRestaurantResult[]>([]);
  const [cuisineFilter, setCuisineFilter] = useState('');
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    loadNearby();
  }, [cuisineFilter]);

  const loadNearby = async () => {
    setLoading(true);
    try {
      // 默认深圳南山坐标（生产环境应获取真实定位）
      const res = await api.getNearbyRestaurants(22.5431, 113.9526, 5, cuisineFilter || undefined);
      if (res.data) setRestaurants(res.data as NearbyRestaurantResult[]);
    } catch {}
    setLoading(false);
  };

  const renderRestaurant = ({item}: {item: NearbyRestaurantResult}) => (
    <TouchableOpacity style={styles.card}>
      <View style={styles.cardLeft}>
        <View style={styles.photoPlaceholder}>
          <Text style={styles.photoEmoji}>🍽️</Text>
        </View>
      </View>
      <View style={styles.cardRight}>
        <Text style={styles.name}>{item.restaurant.name}</Text>
        <View style={styles.infoRow}>
          <View style={styles.cuisineTag}>
            <Text style={styles.cuisineText}>{item.restaurant.cuisine_type}</Text>
          </View>
          <Text style={styles.price}>¥{item.restaurant.avg_price}/人</Text>
          <Text style={styles.distance}>{item.distance_km}km</Text>
        </View>
        <Text style={styles.address} numberOfLines={1}>{item.restaurant.address}</Text>
        {item.restaurant.rating > 0 && (
          <Text style={styles.rating}>{'★'.repeat(Math.round(item.restaurant.rating))} {item.restaurant.rating.toFixed(1)}</Text>
        )}
      </View>
    </TouchableOpacity>
  );

  return (
    <View style={styles.container}>
      {/* 菜系筛选 */}
      <View style={styles.filterContainer}>
        <TouchableOpacity
          style={[styles.filterTag, !cuisineFilter && styles.filterActive]}
          onPress={() => setCuisineFilter('')}>
          <Text style={[styles.filterText, !cuisineFilter && styles.filterTextActive]}>全部</Text>
        </TouchableOpacity>
        {CUISINE_TYPES.slice(0, 8).map(c => (
          <TouchableOpacity
            key={c}
            style={[styles.filterTag, cuisineFilter === c && styles.filterActive]}
            onPress={() => setCuisineFilter(cuisineFilter === c ? '' : c)}>
            <Text style={[styles.filterText, cuisineFilter === c && styles.filterTextActive]}>{c}</Text>
          </TouchableOpacity>
        ))}
      </View>

      <FlatList
        data={restaurants}
        keyExtractor={item => String(item.restaurant.id)}
        renderItem={renderRestaurant}
        contentContainerStyle={styles.list}
        refreshing={loading}
        onRefresh={loadNearby}
        ListEmptyComponent={
          <View style={styles.empty}>
            <Text style={styles.emptyText}>📍</Text>
            <Text style={styles.emptySubtext}>附近暂无餐厅数据</Text>
            <Text style={styles.emptyHint}>餐厅数据将在后续版本对接地图 API</Text>
          </View>
        }
      />
    </View>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, backgroundColor: '#F5F5F5'},
  filterContainer: {flexDirection: 'row', flexWrap: 'wrap', gap: 6, padding: 12, backgroundColor: '#FFF'},
  filterTag: {paddingHorizontal: 12, paddingVertical: 6, borderRadius: 16, backgroundColor: '#F0F0F0'},
  filterActive: {backgroundColor: '#FFF0E8'},
  filterText: {fontSize: 13, color: '#666'},
  filterTextActive: {color: '#FF6B35', fontWeight: '600'},
  list: {padding: 12},
  card: {
    flexDirection: 'row', backgroundColor: '#FFF', borderRadius: 12, padding: 12,
    marginBottom: 10, shadowColor: '#000', shadowOpacity: 0.03,
    shadowOffset: {width: 0, height: 1}, shadowRadius: 4,
  },
  cardLeft: {marginRight: 12},
  photoPlaceholder: {
    width: 70, height: 70, borderRadius: 10, backgroundColor: '#FFF0E8',
    justifyContent: 'center', alignItems: 'center',
  },
  photoEmoji: {fontSize: 28},
  cardRight: {flex: 1},
  name: {fontSize: 16, fontWeight: '600', color: '#333', marginBottom: 4},
  infoRow: {flexDirection: 'row', alignItems: 'center', gap: 8, marginBottom: 4},
  cuisineTag: {backgroundColor: '#FFF0E8', paddingHorizontal: 8, paddingVertical: 2, borderRadius: 8},
  cuisineText: {fontSize: 12, color: '#FF6B35'},
  price: {fontSize: 13, color: '#666'},
  distance: {fontSize: 13, color: '#999'},
  address: {fontSize: 13, color: '#999', marginBottom: 2},
  rating: {fontSize: 13, color: '#FFB800'},
  empty: {alignItems: 'center', marginTop: 80},
  emptyText: {fontSize: 40},
  emptySubtext: {fontSize: 16, color: '#999', marginTop: 8},
  emptyHint: {fontSize: 13, color: '#CCC', marginTop: 4},
});

export default NearbyScreen;
