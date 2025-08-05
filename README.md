# nps魔改Debug版
## 介绍
  几年前的项目了，现在开源。在原版nps的基础上，增加了nps探测，以及对应的利用方式（如获取cookie，页面等），进行一些简单的二开。未经过大量测试，可能存在bug。
详细用法：可看nps官方
# 二开说明
```
1.流量重新加密
2.参数加密(AES加解密，可以自行修改aes的key，默认是是:12367dsadwqe890x)
3.debug调试模式探测和利用
4.ui修改等
5.更加人性化:socks5代理设置备注等
6.增加401认证,避免被全网扫描(在nps的conf中的good.conf里配置) 401_user_name,401_user_pass
```
# 部分截图
1.和nps一样，只是多了个debug端口设置
![](images/1.png)
2.如果目标开启debug后会自动返回ua头，可点击Debug按钮获取详细
![](images/2.png)
3.获取的cookie都是js语句，直接可以一键设置cookie
![](images/3.png)
4.也可开启socks5代理,密码不设置的话就是随机
![](images/4.png)

## 如何开启debug
 可配合另外一个项目使用：https://github.com/TryGOTry/ChromeDebugLnk