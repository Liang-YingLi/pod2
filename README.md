## 介绍

go+vue开发墨西哥pod2工厂物流项目

![1](docs\picture\6.png)





## 业务流程

![1](docs\picture\5.png)





## 代码逻辑流程图

```
待完善
```







## 部署说明

### 方式一

```
方式一(开发环境)：window主机环境(mysql是docker环境)
	(1) 前置条件：自行配置好go1.20、ocker24.0.7、docker compose2.23.3环境【参考版本】
	(2) 将github我们部门的GDL_POD2_MCS_db、GDL_POD2_MCS_backend拉取下来，放在同一目录
	(3) 修改GDL_POD2_MCS_db\mysqlconf\my.cnf文件为只读(如下图)
	(4) 切换GDL_POD2_MCS_backend的分支到dev (如果用zip方式下载项目，那先切换到dev分支再下载)
	(5) 修改config/config.yaml文件的database.dbHost为127.0.0.1 (如下图)
	(6) 在GDL_POD2_MCS_backend目录下。打开cmd，或者PowerShell，其中一个不行就换另一个
		启动mysql容器，输入：(如果镜像拉取有问题，参考下面的"镜像拉取"小节)
			docker compose up db -d
			
		新开一个窗口，切换到该目录，运行go代码，输入：
			go run ./cmd/pod2
		
	修改代码，重新部署流程
	(1) 修改完代码后，在GDL_POD2_MCS_backend目录下，打开cmd
		输入：go run ./cmd/pod2
```

![1](docs\picture\4.png)

![1](docs\picture\1.png)



### 方式二

```
方式二(开发环境)：window的docker环境
	(1) 前置条件：自行配置好go1.20、docker24.0.7、docker compose2.23.3环境【参考版本】
	(2) 将github我们部门的GDL_POD2_MCS_db、GDL_POD2_MCS_backend拉取下来，放在同一目录
	(3) 修改GDL_POD2_MCS_db\mysqlconf\my.cnf文件为只读(如下图)
	(4) 切换GDL_POD2_MCS_backend的分支到dev (如果用zip方式下载项目，那先切换到dev分支再下载)
	(5) 修改config/config.yaml文件的database.dbHost为mysql_pod2 (如下图)
	(6) 在GDL_POD2_MCS_backend目录下。打开cmd，或者PowerShell，其中一个不行就换另一个
		如果是cmd，输入：(会自动执行版本号最大的release文件，参考"版本名规范"小节)
		【注意别跟该目录下，已有的release版本号冲突】
			set CGO_ENABLED=0&&set GOOS=linux&&set GOARCH=amd64&&go build -o ./dst/release0.0.1 ./cmd/pod2
			
		如果是PowerShell，输入：(会自动执行版本号最大的release文件，参考"版本名规范"小节)
		【注意别跟该目录下，已有的release版本号冲突】
			$Env:CGO_ENABLED = "0"; $Env:GOOS = "linux"; $Env:GOARCH = "amd64"; go build -o ./dst/release0.0.1 ./cmd/pod2
			
		启动go、mysql、dozzle容器，输入：(如果镜像拉取有问题，参考下面的"镜像拉取"小节)
			docker compose up -d
		    
		查看容器日志，在浏览器中输入：
			http://localhost:8888/
		
	修改代码，重新部署流程
	(1) 在GDL_POD2_MCS_backend目录下。打开cmd，或者PowerShell，其中一个不行就换另一个
    	重新生成go执行文件，输入：
        	set CGO_ENABLED=0&&set GOOS=linux&&set GOARCH=amd64&&go build -o ./dst/release0.0.1 ./cmd/pod2
        	
        重新构建，并启动容器，输入：
        	docker compose down
        	docker compose up -d
```

![1](docs\picture\4.png)

![2](docs\picture\2.png)



### 方式三

```
方式三(生产环境)：liunx的docker环境 
	参考方式二(开发环境)
	区别就是把分支切换为main
	待完善...
```





## 其他相关文档

```
都在docs目录下了
		接口文档
		开发功能文档
		问题追踪文档
```
