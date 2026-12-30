# 个人主页维护

访客继续使用静态页面。管理员通过 https://www.yangangwang.com/traffic/ 登录，账号 admin。初始密码仅在服务器 /root/homepage-admin.txt，切勿上传到仓库。浏览器会缓存 Basic 登录信息，建议使用独立的隐私窗口，用完关闭。

## 更新内容

新闻如需链接，请在“链接文字”中复制正文里的文章标题或会议名，仅首次出现的位置可点击。新闻和论文可添加、存草稿、发布、修改和删除。日期填 YYYY-MM 或 YYYY。论文可以选填 DOI 后点击 Crossref 按钮，检查作者顺序、年月和刊名后发布。查询由管理员浏览器直接发给 Crossref。配图支持 JPG、PNG 和 WebP。图片上传后分配随机地址，撤稿和删除不会清除图片，请勿上传保密材料。

2026 年新增新闻与 TokenHOI 已导入后台。其余历史页保存在服务器 /var/lib/homepage/base/。新条目按年月倒序放在历史页之前。服务器以 /var/lib/homepage/entries.json 为准，另需备份 images/、base/ 和站点 papers/。不要用 initial.json 覆盖线上记录。仓库 modules 中是部署时的快照，不会自动与服务器同步。

人员管理支持编辑在校生和校友。选择“转为校友”填写毕业年份及去向后发布，原照片保留但不再展示。请同时备份 /var/lib/homepage/people.json 和站点 images/。roster.json 仅用于首次初始化。

## 服务和证书

- 服务 homepage.service 以 homeweb 运行，使用本机 Unix 套接字。服务不可用时，静态站和已生成的模块仍可读取。
- 个人站 Nginx 的 /var/log/homepage/requests.log 记录请求时间、IP、虚拟主机、协议、方法、路径、状态、字节数和耗时，仅 root 可读，按日轮转保留 30 份。Traffic 单独读取 /var/log/homepage/views.log，不含 URL 参数。按日轮转保留 30 个历史文件。地区来自 DB-IP City Lite，按月更新。统计排除配置中已识别的搜索引擎，不能识别所有机器人。页面切换若没有网络请求则不会计入，PDF 分段请求可能多次计数。
- /etc/cron.d/homepage 每天 03:17、15:17 调用 /opt/homepage/renew.sh，仅续签 yangangwang.com 和 www.yangangwang.com。保留 80 端口的 /.well-known/acme-challenge/。手工验证用 certbot renew --cert-name yangangwang.com --dry-run。检查日志用 journalctl -t homepage-renew。
- 首次切换备份在 /root/homepage-backup-20261230-193414/。回退时恢复原 nginx.conf 和首页，确认旧证书仍有效，执行 nginx -t 后平滑重载，并重新安排旧证书续期。install.sh 仅适用于首次迁移前的原始站点，不应用于日常更新。

## 本地

在 siteadmin 目录运行 go test ./... 和 go run . preview，打开 http://127.0.0.1:18763/traffic/ 。预览不需要密码，只监听本机，编辑结果在用户缓存目录 yangang-homepage/preview，不会发布。Linux 版本使用 GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o admin . 编译，更新 /opt/homepage/admin 后重启 homepage.service。

## 自动化访问

在服务器 /etc/systemd/system/homepage.service.d/automation.conf 的 [Service] 下设置 Environment="HOMEPAGE_AUTOMATED_IPS=地址1 地址2"，填写以空格分隔的完整 IP 地址。修改后执行 systemctl daemon-reload 和 systemctl restart homepage。Traffic 读取历史及实时日志时，将名单内地址和已识别的爬虫统一归入自动化请求，不重复计数。原始日志不变。
