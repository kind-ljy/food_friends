import React, {useState, useCallback} from 'react';
import {
  View, Text, FlatList, TouchableOpacity, StyleSheet, RefreshControl,
} from 'react-native';
import {useFocusEffect} from '@react-navigation/native';
import {Post} from '../../types';
import * as api from '../../api';

const HomeScreen = ({navigation}: any) => {
  const [posts, setPosts] = useState<Post[]>([]);
  const [refreshing, setRefreshing] = useState(false);
  const [page, setPage] = useState(1);

  const loadPosts = async (p = 1) => {
    try {
      const res = await api.listPosts({page: p, page_size: 20});
      if (res.data) {
        setPosts(p === 1 ? res.data.posts || [] : [...posts, ...(res.data.posts || [])]);
        setPage(p);
      }
    } catch {}
  };

  useFocusEffect(
    useCallback(() => {
      loadPosts(1);
    }, []),
  );

  const onRefresh = async () => {
    setRefreshing(true);
    await loadPosts(1);
    setRefreshing(false);
  };

  const formatTime = (t: string) => {
    const d = new Date(t);
    return `${d.getMonth() + 1}/${d.getDate()} ${d.getHours()}:${String(d.getMinutes()).padStart(2, '0')}`;
  };

  const renderPost = ({item}: {item: Post}) => (
    <TouchableOpacity
      style={styles.card}
      onPress={() => navigation.navigate('PostDetail', {postId: item.id})}>
      <View style={styles.cardHeader}>
        <View style={styles.cuisineTag}>
          <Text style={styles.cuisineText}>{item.cuisine_type}</Text>
        </View>
        <Text style={styles.statusText}>
          {item.current_people}/{item.max_people}人
        </Text>
      </View>
      <Text style={styles.cardTitle}>{item.title}</Text>
      {item.description ? <Text style={styles.cardDesc} numberOfLines={2}>{item.description}</Text> : null}
      <View style={styles.cardFooter}>
        <Text style={styles.footerText}>📍 {item.location_name || '待定'}</Text>
        <Text style={styles.footerText}>🕐 {formatTime(item.dining_time)}</Text>
      </View>
    </TouchableOpacity>
  );

  return (
    <View style={styles.container}>
      <FlatList
        data={posts}
        keyExtractor={item => String(item.id)}
        renderItem={renderPost}
        refreshControl={<RefreshControl refreshing={refreshing} onRefresh={onRefresh} tintColor="#FF6B35" />}
        onEndReached={() => loadPosts(page + 1)}
        onEndReachedThreshold={0.3}
        contentContainerStyle={styles.list}
        ListEmptyComponent={
          <View style={styles.empty}>
            <Text style={styles.emptyText}>还没有约饭帖子</Text>
            <Text style={styles.emptySubtext}>点击右上角发布第一个吧！</Text>
          </View>
        }
      />
      <TouchableOpacity style={styles.fab} onPress={() => navigation.navigate('CreatePost')}>
        <Text style={styles.fabText}>+</Text>
      </TouchableOpacity>
    </View>
  );
};

const styles = StyleSheet.create({
  container: {flex: 1, backgroundColor: '#F5F5F5'},
  list: {padding: 12},
  card: {
    backgroundColor: '#FFF', borderRadius: 12, padding: 16,
    marginBottom: 12, shadowColor: '#000', shadowOpacity: 0.05,
    shadowOffset: {width: 0, height: 2}, shadowRadius: 8, elevation: 2,
  },
  cardHeader: {flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', marginBottom: 8},
  cuisineTag: {backgroundColor: '#FFF0E8', paddingHorizontal: 10, paddingVertical: 4, borderRadius: 12},
  cuisineText: {color: '#FF6B35', fontSize: 13, fontWeight: '600'},
  statusText: {color: '#999', fontSize: 13},
  cardTitle: {fontSize: 17, fontWeight: 'bold', color: '#333', marginBottom: 4},
  cardDesc: {fontSize: 14, color: '#666', marginBottom: 8},
  cardFooter: {flexDirection: 'row', justifyContent: 'space-between'},
  footerText: {fontSize: 13, color: '#999'},
  empty: {alignItems: 'center', marginTop: 100},
  emptyText: {fontSize: 18, color: '#999'},
  emptySubtext: {fontSize: 14, color: '#CCC', marginTop: 8},
  fab: {
    position: 'absolute', right: 20, bottom: 20, width: 56, height: 56,
    borderRadius: 28, backgroundColor: '#FF6B35', justifyContent: 'center',
    alignItems: 'center', shadowColor: '#FF6B35', shadowOpacity: 0.3,
    shadowOffset: {width: 0, height: 4}, shadowRadius: 8, elevation: 4,
  },
  fabText: {fontSize: 28, color: '#FFF', fontWeight: 'bold', marginTop: -2},
});

export default HomeScreen;
