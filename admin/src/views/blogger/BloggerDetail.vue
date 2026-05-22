<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ArrowLeft, CircleCheck, CircleClose, Picture } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getBloggers, reviewBlogger } from '../../api/blogger'

const route = useRoute()
const router = useRouter()
const userId = route.params.userId

const loading = ref(true)
const submitting = ref(false)
const blogger = ref(null)
const rejectDialogVisible = ref(false)
const rejectReason = ref('')

async function fetchBlogger() {
  loading.value = true

  try {
    const primaryRes = await getBloggers({ user_id: userId, page: 1, page_size: 1 })
    const primaryList = primaryRes.data?.list || []
    blogger.value = primaryList.find((item) => String(item.user_id) === String(userId)) || null

    if (!blogger.value) {
      const fallbackRes = await getBloggers({ page: 1, page_size: 100 })
      const all = fallbackRes.data?.list || []
      blogger.value = all.find((item) => String(item.user_id) === String(userId)) || null
    }
  } finally {
    loading.value = false
  }
}

async function handleApprove() {
  await ElMessageBox.confirm('确认通过该博主的实名认证？', '审核确认', {
    confirmButtonText: '确认通过',
    cancelButtonText: '取消',
    type: 'success',
  })

  submitting.value = true
  try {
    await reviewBlogger(userId, { approved: true, reason: '' })
    ElMessage.success('审核通过！博主已完成入驻')
    await fetchBlogger()
  } finally {
    submitting.value = false
  }
}

function openRejectDialog() {
  rejectReason.value = ''
  rejectDialogVisible.value = true
}

async function handleReject() {
  if (!rejectReason.value.trim()) {
    ElMessage.warning('请填写拒绝原因')
    return
  }

  submitting.value = true
  try {
    await reviewBlogger(userId, { approved: false, reason: rejectReason.value.trim() })
    ElMessage.success('已拒绝该博主认证申请')
    rejectDialogVisible.value = false
    await fetchBlogger()
  } finally {
    submitting.value = false
  }
}

function maskIdCard(id) {
  if (!id) return '-'
  if (id.length <= 8) return id
  return `${id.slice(0, 6)}********${id.slice(-2)}`
}

const statusMap = {
  pending: { label: '待审核', type: 'warning' },
  approved: { label: '已通过', type: 'success' },
  rejected: { label: '已拒绝', type: 'danger' },
}

const platformMap = {
  xiaohongshu: '小红书 📕',
  douyin: '抖音 🎵',
  weibo: '微博 🌐',
  bilibili: 'B站 📺',
}

const isPending = computed(() => blogger.value?.verify_status === 'pending')
const reviewedAt = computed(() => blogger.value?.reviewed_at || blogger.value?.updated_at)
const tagList = computed(() => {
  if (!blogger.value?.tags) return []
  return String(blogger.value.tags)
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean)
})

onMounted(fetchBlogger)
</script>

<template>
  <div>
    <div class="toolbar">
      <el-button :icon="ArrowLeft" @click="router.back()">返回列表</el-button>
    </div>

    <div v-if="loading" class="loading-wrap">
      <el-icon class="is-loading" size="36"><Loading /></el-icon>
    </div>

    <el-empty v-else-if="!blogger" description="博主不存在" />

    <el-row v-else :gutter="16">
      <el-col :xs="24" :lg="8">
        <el-card class="detail-card">
          <template #header><span class="card-title">👤 基本信息</span></template>
          <div class="profile-top">
            <el-avatar :size="80" :src="blogger.avatar">{{ blogger.nickname?.charAt(0) || '?' }}</el-avatar>
            <div class="profile-name">{{ blogger.nickname || '未设置昵称' }}</div>
            <el-tag :type="statusMap[blogger.verify_status]?.type" size="default" class="status-tag">
              {{ statusMap[blogger.verify_status]?.label || blogger.verify_status }}
            </el-tag>
          </div>

          <el-descriptions :column="1" border size="small">
            <el-descriptions-item label="用户ID">{{ blogger.user_id }}</el-descriptions-item>
            <el-descriptions-item label="手机号">{{ blogger.phone || '-' }}</el-descriptions-item>
            <el-descriptions-item label="所在城市">{{ blogger.city || '-' }}</el-descriptions-item>
            <el-descriptions-item label="主要平台">{{ platformMap[blogger.platform] || blogger.platform || '-' }}</el-descriptions-item>
            <el-descriptions-item label="粉丝数">{{ blogger.followers_count ? blogger.followers_count.toLocaleString() : '-' }}</el-descriptions-item>
            <el-descriptions-item label="社媒主页">
              <el-link v-if="blogger.social_url" :href="blogger.social_url" target="_blank" type="primary">查看主页</el-link>
              <span v-else>-</span>
            </el-descriptions-item>
          </el-descriptions>

          <div v-if="blogger.bio" class="section-block">
            <div class="section-title">个人简介</div>
            <div class="bio-box">{{ blogger.bio }}</div>
          </div>

          <div v-if="tagList.length" class="section-block">
            <div class="section-title">擅长标签</div>
            <div class="tag-list">
              <el-tag v-for="tag in tagList" :key="tag" size="small" effect="plain">{{ tag }}</el-tag>
            </div>
          </div>
        </el-card>
      </el-col>

      <el-col :xs="24" :lg="10">
        <el-card class="detail-card">
          <template #header><span class="card-title">📋 实名认证材料</span></template>

          <el-descriptions :column="1" border size="small" class="material-desc">
            <el-descriptions-item label="真实姓名">
              <span class="highlight-text">{{ blogger.real_name || '-' }}</span>
            </el-descriptions-item>
            <el-descriptions-item label="身份证号">
              <el-tag type="info" class="mono-tag">{{ maskIdCard(blogger.id_card) }}</el-tag>
            </el-descriptions-item>
          </el-descriptions>

          <div>
            <div class="section-title image-title">📷 证件照片</div>
            <el-row :gutter="12">
              <el-col :span="12">
                <div class="id-card-label">身份证正面</div>
                <el-image
                  v-if="blogger.id_card_front"
                  :src="blogger.id_card_front"
                  :preview-src-list="[blogger.id_card_front]"
                  fit="cover"
                  class="id-card-img"
                >
                  <template #error>
                    <div class="id-card-placeholder">
                      <el-icon size="32" color="#c0c4cc"><Picture /></el-icon>
                      <div>图片加载失败</div>
                    </div>
                  </template>
                </el-image>
                <div v-else class="id-card-placeholder">
                  <el-icon size="32" color="#c0c4cc"><Picture /></el-icon>
                  <div class="placeholder-text">未上传</div>
                </div>
              </el-col>
              <el-col :span="12">
                <div class="id-card-label">身份证背面</div>
                <el-image
                  v-if="blogger.id_card_back"
                  :src="blogger.id_card_back"
                  :preview-src-list="[blogger.id_card_back]"
                  fit="cover"
                  class="id-card-img"
                >
                  <template #error>
                    <div class="id-card-placeholder">
                      <el-icon size="32" color="#c0c4cc"><Picture /></el-icon>
                      <div>图片加载失败</div>
                    </div>
                  </template>
                </el-image>
                <div v-else class="id-card-placeholder">
                  <el-icon size="32" color="#c0c4cc"><Picture /></el-icon>
                  <div class="placeholder-text">未上传</div>
                </div>
              </el-col>
            </el-row>
          </div>

          <el-alert
            v-if="blogger.verify_status === 'rejected' && blogger.reject_reason"
            type="error"
            show-icon
            :closable="false"
            :title="`拒绝原因：${blogger.reject_reason}`"
            class="reject-alert"
          />
        </el-card>
      </el-col>

      <el-col :xs="24" :lg="6">
        <el-card class="detail-card">
          <template #header><span class="card-title">✅ 审核操作</span></template>

          <div v-if="isPending">
            <el-alert type="warning" show-icon :closable="false" class="action-alert">
              <template #title>该博主正在等待审核，请核实以上材料后操作</template>
            </el-alert>

            <div class="action-buttons">
              <el-button type="success" size="large" class="full-btn" :icon="CircleCheck" :loading="submitting" @click="handleApprove">
                审核通过 · 允许入驻
              </el-button>
              <el-button type="danger" size="large" class="full-btn" :icon="CircleClose" :loading="submitting" @click="openRejectDialog">
                拒绝认证
              </el-button>
            </div>
          </div>

          <div v-else-if="blogger.verify_status === 'approved'">
            <el-result icon="success" title="审核已通过" sub-title="该博主已完成入驻，可接受商单" class="result-block" />
          </div>

          <div v-else-if="blogger.verify_status === 'rejected'">
            <el-result icon="error" title="审核已拒绝" :sub-title="`原因：${blogger.reject_reason || '无'}`" class="result-block" />
            <el-button class="full-btn" :loading="submitting" @click="handleApprove">重新审核通过</el-button>
          </div>

          <div class="time-panel">
            <el-descriptions :column="1" size="small">
              <el-descriptions-item label="提交时间">{{ blogger.created_at ? new Date(blogger.created_at).toLocaleString('zh-CN') : '-' }}</el-descriptions-item>
              <el-descriptions-item label="审核时间">{{ reviewedAt ? new Date(reviewedAt).toLocaleString('zh-CN') : '-' }}</el-descriptions-item>
              <el-descriptions-item label="更新时间">{{ blogger.updated_at ? new Date(blogger.updated_at).toLocaleString('zh-CN') : '-' }}</el-descriptions-item>
            </el-descriptions>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-dialog v-model="rejectDialogVisible" title="填写拒绝原因" width="440px" :close-on-click-modal="false">
      <el-alert type="info" show-icon :closable="false" class="dialog-alert">
        <template #title>拒绝原因将通知到博主，请填写清晰具体的原因以便博主修正后重新提交。</template>
      </el-alert>
      <el-form>
        <el-form-item label="拒绝原因" required>
          <el-input
            v-model="rejectReason"
            type="textarea"
            :rows="4"
            placeholder="例如：身份证照片模糊，请重新上传清晰照片"
            maxlength="200"
            show-word-limit
          />
        </el-form-item>
      </el-form>
      <div class="quick-reasons">
        <div class="quick-reasons-title">常用原因：</div>
        <div class="tag-list">
          <el-tag
            v-for="reason in ['身份证照片不清晰', '信息填写有误', '证件已过期', '姓名与证件不符']"
            :key="reason"
            size="small"
            effect="plain"
            class="reason-tag"
            @click="rejectReason = reason"
          >
            {{ reason }}
          </el-tag>
        </div>
      </div>
      <template #footer>
        <el-button @click="rejectDialogVisible = false">取消</el-button>
        <el-button type="danger" :loading="submitting" @click="handleReject">确认拒绝</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.toolbar {
  margin-bottom: 16px;
}

.loading-wrap {
  padding: 60px;
  text-align: center;
}

.detail-card {
  height: 100%;
  margin-bottom: 16px;
}

.card-title {
  font-size: 15px;
  font-weight: 600;
}

.profile-top {
  margin-bottom: 20px;
  text-align: center;
}

.profile-name {
  margin-top: 12px;
  font-size: 18px;
  font-weight: 600;
}

.status-tag {
  margin-top: 8px;
}

.section-block {
  margin-top: 16px;
}

.section-title {
  margin-bottom: 8px;
  font-size: 13px;
  font-weight: 500;
  color: #606266;
}

.bio-box {
  padding: 10px;
  line-height: 1.6;
  font-size: 13px;
  color: #303133;
  background: #f5f7fa;
  border-radius: 6px;
}

.tag-list {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.material-desc {
  margin-bottom: 20px;
}

.highlight-text {
  font-size: 15px;
  font-weight: 600;
}

.mono-tag {
  font-family: monospace;
}

.image-title {
  margin-bottom: 10px;
}

.id-card-label {
  margin-bottom: 6px;
  font-size: 12px;
  color: #606266;
  text-align: center;
}

.id-card-img {
  display: block;
  width: 100%;
  height: 140px;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
}

.id-card-placeholder {
  width: 100%;
  height: 140px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  border: 2px dashed #dcdfe6;
  border-radius: 8px;
}

.placeholder-text {
  font-size: 12px;
  color: #c0c4cc;
}

.reject-alert,
.action-alert,
.dialog-alert {
  margin-bottom: 16px;
}

.action-buttons {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.full-btn {
  width: 100%;
}

.result-block {
  padding: 16px 0;
}

.time-panel {
  margin-top: 24px;
}

.quick-reasons {
  margin-top: 8px;
}

.quick-reasons-title {
  margin-bottom: 8px;
  font-size: 12px;
  color: #909399;
}

.reason-tag {
  cursor: pointer;
}
</style>
