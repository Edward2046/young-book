<template>
  <view class="container">
    <view class="form-card">
      <view class="form-title">社媒信息</view>

      <view class="form-item">
        <view class="form-label required">主要平台</view>
        <view class="platform-list">
          <view
            v-for="p in platforms"
            :key="p.value"
            class="platform-tag"
            :class="{ active: form.platform === p.value }"
            @tap="form.platform = p.value"
          >
            {{ p.emoji }} {{ p.label }}
          </view>
        </view>
      </view>

      <view class="form-item">
        <view class="form-label required">社媒主页链接</view>
        <input class="form-input" v-model="form.socialUrl" placeholder="请粘贴您的主页链接" />
      </view>

      <view class="form-item">
        <view class="form-label required">粉丝数</view>
        <input class="form-input" v-model="form.followersCount" type="number" placeholder="请输入粉丝数量" />
      </view>

      <view class="form-item">
        <view class="form-label required">所在城市</view>
        <input class="form-input" v-model="form.city" placeholder="如：上海" />
      </view>

      <view class="form-item">
        <view class="form-label">个人简介</view>
        <textarea class="form-textarea" v-model="form.bio" placeholder="介绍一下自己的内容风格..." maxlength="200" />
      </view>

      <view class="form-item">
        <view class="form-label">擅长标签</view>
        <view class="tag-tips">点击选择（最多5个）</view>
        <view class="tag-list">
          <view
            v-for="tag in allTags"
            :key="tag"
            class="tag-item"
            :class="{ active: selectedTags.includes(tag) }"
            @tap="toggleTag(tag)"
          >{{ tag }}</view>
        </view>
      </view>
    </view>

    <view class="btn-wrap">
      <button class="submit-btn" :disabled="submitting" @tap="handleSubmit">
        {{ submitting ? '保存中...' : '保存资料' }}
      </button>
    </view>
  </view>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { onShow } from '@dcloudio/uni-app'
import { api } from '../../utils/request'

const submitting = ref(false)
const selectedTags = ref<string[]>([])

const form = reactive({
  platform: '',
  socialUrl: '',
  followersCount: '',
  city: '',
  bio: '',
})

const platforms = [
  { value: 'xiaohongshu', label: '小红书', emoji: '📕' },
  { value: 'douyin', label: '抖音', emoji: '🎵' },
  { value: 'weibo', label: '微博', emoji: '🌐' },
  { value: 'bilibili', label: 'B站', emoji: '📺' },
]

const allTags = ['美食', '旅游', '美妆', '穿搭', '健身', '探店', '好物推荐', '生活方式', '母婴', '宠物']

function toggleTag(tag: string) {
  const idx = selectedTags.value.indexOf(tag)
  if (idx > -1) {
    selectedTags.value.splice(idx, 1)
  } else if (selectedTags.value.length < 5) {
    selectedTags.value.push(tag)
  } else {
    uni.showToast({ title: '最多选5个标签', icon: 'none' })
  }
}

async function loadProfile() {
  try {
    const res: any = await api.getBloggerProfile()
    if (res.data) {
      const p = res.data
      form.platform = p.platform || ''
      form.socialUrl = p.social_url || ''
      form.followersCount = p.followers_count ? String(p.followers_count) : ''
      form.city = p.city || ''
      form.bio = p.bio || ''
      selectedTags.value = p.tags ? p.tags.split(',').filter(Boolean) : []
    }
  } catch {}
}

async function handleSubmit() {
  if (!form.platform) { uni.showToast({ title: '请选择主要平台', icon: 'none' }); return }
  if (!form.socialUrl) { uni.showToast({ title: '请填写社媒主页链接', icon: 'none' }); return }
  if (!form.city) { uni.showToast({ title: '请填写所在城市', icon: 'none' }); return }

  submitting.value = true
  try {
    await api.updateBloggerInfo({
      platform: form.platform,
      social_url: form.socialUrl,
      followers_count: Number(form.followersCount) || 0,
      city: form.city,
      bio: form.bio,
      tags: selectedTags.value.join(','),
    })
    uni.showToast({ title: '保存成功', icon: 'success' })
  } catch {
    uni.showToast({ title: '保存失败', icon: 'none' })
  } finally {
    submitting.value = false
  }
}

onShow(loadProfile)
</script>

<style scoped>
.container { min-height: 100vh; background: #f5f7fa; padding: 24rpx; padding-bottom: 60rpx; }
.form-card { background: #fff; border-radius: 20rpx; padding: 32rpx; margin-bottom: 24rpx; box-shadow: 0 2rpx 16rpx rgba(0,0,0,0.06); }
.form-title { font-size: 30rpx; font-weight: 700; color: #303133; margin-bottom: 28rpx; }
.form-item { margin-bottom: 28rpx; }
.form-label { font-size: 28rpx; color: #303133; margin-bottom: 12rpx; font-weight: 500; }
.form-label.required::before { content: '*'; color: #f56c6c; margin-right: 6rpx; }
.form-input { width: 100%; height: 88rpx; background: #f5f7fa; border-radius: 12rpx; padding: 0 24rpx; font-size: 28rpx; color: #303133; box-sizing: border-box; border: 2rpx solid transparent; }
.form-textarea { width: 100%; height: 160rpx; background: #f5f7fa; border-radius: 12rpx; padding: 20rpx 24rpx; font-size: 28rpx; color: #303133; box-sizing: border-box; }
.platform-list { display: flex; flex-wrap: wrap; gap: 16rpx; }
.platform-tag { padding: 14rpx 28rpx; border-radius: 40rpx; font-size: 26rpx; border: 2rpx solid #e4e7ed; color: #606266; background: #f5f7fa; }
.platform-tag.active { border-color: #764ba2; color: #764ba2; background: #f3f0ff; font-weight: 600; }
.tag-tips { font-size: 24rpx; color: #909399; margin-bottom: 12rpx; }
.tag-list { display: flex; flex-wrap: wrap; gap: 12rpx; }
.tag-item { padding: 10rpx 24rpx; border-radius: 32rpx; font-size: 24rpx; border: 2rpx solid #e4e7ed; color: #606266; background: #f5f7fa; }
.tag-item.active { border-color: #764ba2; color: #764ba2; background: #f3f0ff; }
.btn-wrap { padding: 0 8rpx; }
.submit-btn { width: 100%; height: 96rpx; background: linear-gradient(135deg, #667eea, #764ba2); color: #fff; font-size: 32rpx; font-weight: 600; border-radius: 48rpx; border: none; letter-spacing: 2rpx; }
.submit-btn::after { border: none; }
</style>
